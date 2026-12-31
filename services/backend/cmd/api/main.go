package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/email"
	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
	"github.com/vivek6201/biolynq/internal/adapters/oauth"
	"github.com/vivek6201/biolynq/internal/adapters/storage"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/config"
	"github.com/vivek6201/biolynq/internal/db"
	adminrepo "github.com/vivek6201/biolynq/internal/repository/admin"
	analyticsrepo "github.com/vivek6201/biolynq/internal/repository/analytics"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	adminsvc "github.com/vivek6201/biolynq/internal/services/admin"
	analyticssvc "github.com/vivek6201/biolynq/internal/services/analytics"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	linksvc "github.com/vivek6201/biolynq/internal/services/link"
	profilesvc "github.com/vivek6201/biolynq/internal/services/profile"
	redirectsvc "github.com/vivek6201/biolynq/internal/services/redirect"
	shortenersvc "github.com/vivek6201/biolynq/internal/services/shortener"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	gdb, err := db.Connect(ctx, cfg)
	if err != nil {
		slog.Error("failed to connect postgres", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(gdb); err != nil {
			slog.Error("failed to close postgres", "error", err)
		}
	}()

	cacheClient, err := cache.Connect(ctx, cfg.RedisURL)
	if err != nil {
		slog.Error("failed to connect cache", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := cacheClient.Close(); err != nil {
			slog.Error("failed to close cache", "error", err)
		}
	}()

	cacheStore := cache.NewCache(cacheClient)

	// Repositories
	userRepo := authrepo.NewUserRepository(gdb)
	sessionRepo := authrepo.NewSessionRepository(gdb)
	oauthAccountRepo := authrepo.NewOAuthAccountRepository(gdb)
	profileRepo := profilerepo.NewRepository(gdb)
	bioLinkRepo := linkrepo.NewBioLinkRepository(gdb)
	shortLinkRepo := linkrepo.NewShortLinkRepository(gdb)
	adminRepo := authrepo.NewAdminRepository(gdb)
	adminSessionRepo := authrepo.NewAdminSessionRepository(gdb)
	adminConsoleRepo := adminrepo.NewConsoleRepository(gdb)
	analyticsRepo := analyticsrepo.NewRepository(gdb)

	// Services
	streamAdapter := stream.NewRedisStream(cacheClient.Raw)
	clickPub := stream.NewTelemetryPublisher(streamAdapter)
	authSvc := authsvc.NewAuthService(userRepo, sessionRepo, profileRepo, cacheStore).
		WithOAuthAccounts(oauthAccountRepo)
	adminAuthSvc := authsvc.NewAdminAuthService(adminRepo, adminSessionRepo, cacheStore)
	adminConsoleSvc := adminsvc.NewConsoleService(adminConsoleRepo, sessionRepo, adminSessionRepo, cacheStore).
		WithAuditPublisher(stream.NewAuditPublisher(streamAdapter))
	slog.Info("async audit log publisher enabled", "stream", stream.StreamKey(stream.AuditStreamName))
	profileSvc := profilesvc.NewProfileService(profileRepo, cacheStore).WithPublicAssetBaseURL(cfg.S3PublicBaseURL)
	shortenerSvc := shortenersvc.NewShortenerService(shortLinkRepo, cacheStore)
	linkSvc := linksvc.NewLinkService(bioLinkRepo, profileRepo, shortenerSvc, cacheStore).WithPublicAssetBaseURL(cfg.S3PublicBaseURL)
	redirectSvc := redirectsvc.NewRedirectService(shortLinkRepo, bioLinkRepo, cacheStore, clickPub)
	analyticsSvc := analyticssvc.NewAnalyticsService(analyticsRepo, profileRepo, bioLinkRepo, shortLinkRepo, cacheStore)

	// Email adapter: enqueue jobs asynchronously onto Redis Stream bl:v1:stream:emails
	// so API requests return immediately while cmd/worker renders templates & delivers mail.
	emailPub := stream.NewEmailPublisher(streamAdapter)
	emailSender := email.NewAsyncSender(emailPub)
	authSvc.WithEmailSender(emailSender, cfg.AppURL)
	adminConsoleSvc.WithEmailSender(emailSender)
	slog.Info("async email publisher enabled", "stream", stream.StreamKey(stream.EmailStreamName))

	// Object Storage (RustFS in dev, Cloudflare R2 / AWS S3 in prod)
	var uploadHandler *handler.UploadHandler
	if cfg.S3Endpoint != "" && cfg.S3Bucket != "" && cfg.S3AccessKeyID != "" && cfg.S3SecretAccessKey != "" {
		objectStore, err := storage.NewS3Store(storage.S3Config{
			Endpoint:        cfg.S3Endpoint,
			PresignEndpoint: cfg.S3PresignEndpoint,
			Region:          cfg.S3Region,
			Bucket:          cfg.S3Bucket,
			AccessKeyID:     cfg.S3AccessKeyID,
			SecretAccessKey: cfg.S3SecretAccessKey,
			PublicBaseURL:   cfg.S3PublicBaseURL,
			UsePathStyle:    cfg.S3UsePathStyle,
		})
		if err != nil {
			slog.Error("failed to initialize object storage", "error", err)
			os.Exit(1)
		}
		uploadHandler = handler.NewUploadHandler(objectStore)
		slog.Info("object storage enabled", "bucket", cfg.S3Bucket, "endpoint", cfg.S3Endpoint)
	} else {
		slog.Warn("object storage env vars not set; /v1/uploads/presign disabled")
	}

	// OAuth providers (swappable registry: Google now, GitHub easily added later)
	oauthRegistry := oauth.NewRegistry()
	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		redirectBase := cfg.OAuthRedirectBaseURL
		if redirectBase == "" {
			redirectBase = "http://localhost:" + cfg.Port
		}
		oauthRegistry.Register(oauth.NewGoogleProvider(oauth.GoogleConfig{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  redirectBase + "/v1/auth/oauth/google/callback",
		}))
		slog.Info("google oauth enabled", "redirect_url", redirectBase+"/v1/auth/oauth/google/callback")
	} else {
		slog.Warn("GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET not set; Google OAuth disabled")
	}
	oauthHandler := handler.NewOAuthHandler(oauthRegistry, authSvc, cfg.AppURL)

	// HTTP Adapter
	app := router.New(router.Dependencies{
		Health:        handler.NewHealthHandler(gdb, cacheClient),
		Auth:          handler.NewAuthHandler(authSvc),
		OAuth:         oauthHandler,
		AdminAuth:     handler.NewAdminAuthHandler(adminAuthSvc),
		AdminConsole:  handler.NewAdminConsoleHandler(adminConsoleSvc),
		Profile:       handler.NewProfileHandler(profileSvc).WithTracker(redirectSvc),
		Link:          handler.NewLinkHandler(linkSvc, shortenerSvc),
		Redirect:      handler.NewRedirectHandler(redirectSvc),
		Analytics:     handler.NewAnalyticsHandler(analyticsSvc),
		Upload:        uploadHandler,
		AuthService:   authSvc,
		AdminService:  adminAuthSvc,
		CacheClient:   cacheClient,
		Cache:         cacheStore,
		AllowOrigins:  cfg.AllowOrigins,
		SessionSecret: cfg.SessionSecret,
	})

	go func() {
		slog.Info("starting api server", "port", cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			slog.Error("api server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down api server")

	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
	redirectSvc.Close()
}
