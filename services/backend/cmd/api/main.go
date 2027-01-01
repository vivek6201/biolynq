package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vivek6201/biolynq/internal/bootstrap"
	"github.com/vivek6201/biolynq/internal/config"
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

	app, err := bootstrap.New(ctx, cfg)
	if err != nil {
		slog.Error("failed to bootstrap api server", "error", err)
		os.Exit(1)
	}
	defer app.Close()

	go func() {
		slog.Info("starting api server", "port", cfg.Port)
		if err := app.Router.Listen(":" + cfg.Port); err != nil {
			slog.Error("api server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down api server")

	if err := app.Router.ShutdownWithTimeout(10 * time.Second); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
}
