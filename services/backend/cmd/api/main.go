package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/config"
	"github.com/vivek6201/biolynq/internal/db"
	analyticsrepo "github.com/vivek6201/biolynq/internal/repository/analytics"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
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
	profileRepo := profilerepo.NewRepository(gdb)
	bioLinkRepo := linkrepo.NewBioLinkRepository(gdb)
	shortLinkRepo := linkrepo.NewShortLinkRepository(gdb)
	adminRepo := authrepo.NewAdminRepository(gdb)
	adminSessionRepo := authrepo.NewAdminSessionRepository(gdb)
	analyticsRepo := analyticsrepo.NewRepository(gdb)

	// Services
	streamAdapter := stream.NewRedisStream(cacheClient.Raw)
	clickPub := stream.NewTelemetryPublisher(streamAdapter)
	authSvc := authsvc.NewAuthService(userRepo, sessionRepo, profileRepo, cacheStore)
	adminAuthSvc := authsvc.NewAdminAuthService(adminRepo, adminSessionRepo, cacheStore)
	profileSvc := profilesvc.NewProfileService(profileRepo, cacheStore)
	shortenerSvc := shortenersvc.NewShortenerService(shortLinkRepo, cacheStore)
	linkSvc := linksvc.NewLinkService(bioLinkRepo, profileRepo, shortenerSvc, cacheStore)
	redirectSvc := redirectsvc.NewRedirectService(shortLinkRepo, bioLinkRepo, cacheStore, clickPub)
	analyticsSvc := analyticssvc.NewAnalyticsService(analyticsRepo, profileRepo, bioLinkRepo, shortLinkRepo, cacheStore)

	// HTTP Adapter
	app := router.New(router.Dependencies{
		Health:        handler.NewHealthHandler(gdb, cacheClient),
		Auth:          handler.NewAuthHandler(authSvc),
		AdminAuth:     handler.NewAdminAuthHandler(adminAuthSvc),
		Profile:       handler.NewProfileHandler(profileSvc).WithTracker(redirectSvc),
		Link:          handler.NewLinkHandler(linkSvc, shortenerSvc),
		Redirect:      handler.NewRedirectHandler(redirectSvc),
		Analytics:     handler.NewAnalyticsHandler(analyticsSvc),
		AuthService:   authSvc,
		AdminService:  adminAuthSvc,
		CacheClient:   cacheClient,
		Cache:         cacheStore,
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
