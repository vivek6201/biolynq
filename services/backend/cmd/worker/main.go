package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/config"
	"github.com/vivek6201/biolynq/internal/db"
	telemetryrepo "github.com/vivek6201/biolynq/internal/repository/telemetry"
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

	worker := telemetrysvc.NewTelemetryWorker(
		streamClient,
		telemetryRepo,
		visitorTracker,
		nil, // optional GeoIP .mmdb resolver can be plugged in here
		os.Getenv("HOSTNAME"),
		hashSalt,
	)

	if err := worker.Run(ctx); err != nil {
		slog.Error("telemetry worker exited with error", "error", err)
		os.Exit(1)
	}
	slog.Info("telemetry worker stopped cleanly")
}
