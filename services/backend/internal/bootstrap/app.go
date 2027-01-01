package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/config"
	"github.com/vivek6201/biolynq/internal/db"
)

// App holds the wired HTTP server and lifecycle cleanup handles.
type App struct {
	Router   *fiber.App
	DB       *gorm.DB
	Cache    *cache.Client
	Services *Services
}

// New connects infrastructure dependencies and wires all repositories, services,
// integrations, and HTTP routes for the API server.
func New(ctx context.Context, cfg *config.Config) (*App, error) {
	gdb, err := db.Connect(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	cacheClient, err := cache.Connect(ctx, cfg.RedisURL)
	if err != nil {
		_ = db.Close(gdb)
		return nil, fmt.Errorf("connect cache: %w", err)
	}

	cacheStore := cache.NewCache(cacheClient)
	streamAdapter := stream.NewRedisStream(cacheClient.Raw)

	repos := newRepositories(gdb)
	paymentRegistry := newPaymentRegistry(cfg)
	svcs := newServices(cfg, repos, cacheStore, streamAdapter, paymentRegistry)

	uploadHandler, err := newUploadHandler(cfg)
	if err != nil {
		_ = cacheClient.Close()
		_ = db.Close(gdb)
		return nil, fmt.Errorf("init object storage: %w", err)
	}

	oauthRegistry := newOAuthRegistry(cfg)
	app := newRouter(cfg, gdb, cacheClient, cacheStore, svcs, uploadHandler, oauthRegistry)

	return &App{
		Router:   app,
		DB:       gdb,
		Cache:    cacheClient,
		Services: svcs,
	}, nil
}

// Close gracefully shuts down background publishers and infrastructure connections.
func (a *App) Close() {
	if a.Services != nil && a.Services.Redirect != nil {
		a.Services.Redirect.Close()
	}
	if a.Cache != nil {
		if err := a.Cache.Close(); err != nil {
			slog.Error("failed to close cache", "error", err)
		}
	}
	if a.DB != nil {
		if err := db.Close(a.DB); err != nil {
			slog.Error("failed to close postgres", "error", err)
		}
	}
}
