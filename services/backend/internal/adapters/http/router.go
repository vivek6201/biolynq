package http

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	redisadapter "github.com/vivek6201/biolynq/internal/adapters/redis"
)

// Dependencies groups all inbound HTTP handlers and shared adapters wired by the composition root.
type Dependencies struct {
	Health *HealthHandler
	Cache  *redisadapter.Cache
}

// NewRouter configures the Fiber app, global middlewares, and routes.
func NewRouter(deps Dependencies) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:                 "biolynq-api",
		ReadTimeout:             10 * time.Second,
		WriteTimeout:            10 * time.Second,
		IdleTimeout:             60 * time.Second,
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"127.0.0.1", "10.0.0.0/8", "172.16.0.0/12"},
		ProxyHeader:             fiber.HeaderXForwardedFor,
	})

	app.Use(recover.New())
	app.Use(requestid.New())

	app.Get("/healthz", deps.Health.Liveness)
	app.Get("/readyz", deps.Health.Readiness)

	// v1 := app.Group("/v1")

	return app
}
