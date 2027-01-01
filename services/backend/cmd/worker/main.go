package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/email"
	"github.com/vivek6201/biolynq/internal/adapters/geo"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/config"
	"github.com/vivek6201/biolynq/internal/db"
	adminrepo "github.com/vivek6201/biolynq/internal/repository/admin"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	telemetryrepo "github.com/vivek6201/biolynq/internal/repository/telemetry"
	"github.com/vivek6201/biolynq/internal/services/auditworker"
	"github.com/vivek6201/biolynq/internal/services/emailworker"
	"github.com/vivek6201/biolynq/internal/services/maintenance"
	telemetrysvc "github.com/vivek6201/biolynq/internal/services/telemetry"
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

	streamClient := stream.NewRedisStream(cacheClient.Raw)
	visitorTracker := cache.NewVisitorTracker(cacheClient)
	telemetryRepo := telemetryrepo.NewRepository(gdb)

	hashSalt := os.Getenv("ANALYTICS_SALT")
	if hashSalt == "" {
		hashSalt = cfg.SessionSecret
	}
	if hashSalt == "" {
		hashSalt = "biolynq-dev-salt"
	}

	emailProvider, err := email.NewProvider(email.Config{
		Provider: cfg.EmailProvider,
		From:     cfg.EmailFrom,
		APIKey:   cfg.ResendAPIKey,
	})
	if err != nil {
		slog.Error("failed to initialize email provider", "error", err)
		os.Exit(1)
	}
	emailMailer := email.NewMailer(emailProvider)
	slog.Info("email adapter initialized in worker", "provider", cfg.EmailProvider, "from", cfg.EmailFrom)

	var geoResolver telemetrysvc.GeoResolver
	if cfg.GeoIPMMDBPath != "" {
		mmdb, err := geo.OpenMMDB(cfg.GeoIPMMDBPath)
		if err != nil {
			slog.Warn("failed to open GeoIP mmdb; continuing without geolocation", "path", cfg.GeoIPMMDBPath, "error", err)
		} else {
			defer func() {
				if err := mmdb.Close(); err != nil {
					slog.Error("failed to close geoip mmdb", "error", err)
				}
			}()
			geoResolver = mmdb
			slog.Info("geoip mmdb resolver enabled", "path", cfg.GeoIPMMDBPath)
		}
	} else {
		slog.Warn("GEOIP_MMDB_PATH not set; country/city analytics disabled")
	}

	hostname := os.Getenv("HOSTNAME")
	telemetryWorker := telemetrysvc.NewTelemetryWorker(
		streamClient,
		telemetryRepo,
		visitorTracker,
		geoResolver,
		hostname,
		hashSalt,
	)
	emailWorker := emailworker.NewEmailWorker(streamClient, emailMailer, hostname)
	auditWorker := auditworker.NewAuditWorker(streamClient, adminrepo.NewConsoleRepository(gdb), hostname)
	asyncEmailSender := email.NewAsyncSender(stream.NewEmailPublisher(streamClient))
	maintenanceWorker := maintenance.NewWorker(
		maintenance.DisableUnverifiedAccountsTask(
			authrepo.NewUserRepository(gdb),
			cache.NewCache(cacheClient),
			asyncEmailSender,
		),
	)

	eg, gCtx := errgroup.WithContext(ctx)
	eg.Go(func() error { return telemetryWorker.Run(gCtx) })
	eg.Go(func() error { return emailWorker.Run(gCtx) })
	eg.Go(func() error { return auditWorker.Run(gCtx) })
	eg.Go(func() error { return maintenanceWorker.Run(gCtx) })

	if err := eg.Wait(); err != nil {
		slog.Error("worker exited with error", "error", err)
		os.Exit(1)
	}
	slog.Info("workers stopped cleanly")
}
