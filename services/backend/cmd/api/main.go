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
	userRepo := repository.NewUserRepository(gdb)
	sessionRepo := repository.NewSessionRepository(gdb)
	profileRepo := repository.NewProfileRepository(gdb)
	bioLinkRepo := repository.NewBioLinkRepository(gdb)
	shortLinkRepo := repository.NewShortLinkRepository(gdb)
	adminRepo := repository.NewAdminRepository(gdb)
	adminSessionRepo := repository.NewAdminSessionRepository(gdb)

	// Services
	streamAdapter := stream.NewRedisStream(cacheClient.Raw)
	clickPub := stream.NewTelemetryPublisher(streamAdapter)
	authSvc := services.NewAuthService(userRepo, sessionRepo, profileRepo, cacheStore)
	adminAuthSvc := services.NewAdminAuthService(adminRepo, adminSessionRepo, cacheStore)
	profileSvc := services.NewProfileService(profileRepo, cacheStore)
	shortenerSvc := services.NewShortenerService(shortLinkRepo, cacheStore)
	linkSvc := services.NewLinkService(bioLinkRepo, profileRepo, shortenerSvc, cacheStore)
	redirectSvc := services.NewRedirectService(shortLinkRepo, bioLinkRepo, cacheStore, clickPub)

	// HTTP Adapter
	app := router.New(router.Dependencies{
		Health:        handler.NewHealthHandler(gdb, cacheClient),
		Auth:          handler.NewAuthHandler(authSvc),
		AdminAuth:     handler.NewAdminAuthHandler(adminAuthSvc),
		Profile:       handler.NewProfileHandler(profileSvc),
		Link:          handler.NewLinkHandler(linkSvc, shortenerSvc),
		Redirect:      handler.NewRedirectHandler(redirectSvc),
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
