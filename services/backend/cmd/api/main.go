package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
	redisadapter "github.com/vivek6201/biolynq/internal/adapters/redis"
	"github.com/vivek6201/biolynq/internal/config"
	"github.com/vivek6201/biolynq/internal/db"
	"github.com/vivek6201/biolynq/internal/repository"
	"github.com/vivek6201/biolynq/internal/services"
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

	rdb, err := redisadapter.Connect(ctx, cfg.RedisURL)
	if err != nil {
		slog.Error("failed to connect redis", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := rdb.Close(); err != nil {
			slog.Error("failed to close redis", "error", err)
		}
	}()

	cache := redisadapter.NewCache(rdb)

	// Repositories
	userRepo := repository.NewUserRepository(gdb)
	sessionRepo := repository.NewSessionRepository(gdb)
	profileRepo := repository.NewProfileRepository(gdb)
	adminRepo := repository.NewAdminRepository(gdb)
	adminSessionRepo := repository.NewAdminSessionRepository(gdb)

	// Services
	authSvc := services.NewAuthService(userRepo, sessionRepo, profileRepo, cache)
	adminAuthSvc := services.NewAdminAuthService(adminRepo, adminSessionRepo, cache)

	// HTTP Adapter
	app := router.New(router.Dependencies{
		Health:       handler.NewHealthHandler(gdb, rdb),
		Auth:         handler.NewAuthHandler(authSvc),
		AdminAuth:    handler.NewAdminAuthHandler(adminAuthSvc),
		AuthService:  authSvc,
		AdminService: adminAuthSvc,
		Redis:        rdb,
		Cache:        cache,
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
}
