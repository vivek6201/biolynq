package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/db"
	"github.com/vivek6201/biolynq/internal/utils"
)

// HealthHandler serves liveness and readiness probes.
type HealthHandler struct {
	db    *gorm.DB
	cache *cache.Client
}

// NewHealthHandler constructs a HealthHandler.
func NewHealthHandler(gdb *gorm.DB, cacheClient *cache.Client) *HealthHandler {
	return &HealthHandler{db: gdb, cache: cacheClient}
}

// Liveness responds immediately when the HTTP server is up.
func (h *HealthHandler) Liveness(c *fiber.Ctx) error {
	return utils.OK(c, fiber.Map{"status": "ok"})
}

// Readiness checks PostgreSQL and Redis connectivity.
func (h *HealthHandler) Readiness(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
	defer cancel()

	if err := db.Ping(ctx, h.db); err != nil {
		return utils.FailMessage(c, fiber.StatusServiceUnavailable, "POSTGRES_UNAVAILABLE", "postgres unavailable")
	}

	if err := h.cache.Ping(ctx); err != nil {
		return utils.FailMessage(c, fiber.StatusServiceUnavailable, "REDIS_UNAVAILABLE", "redis unavailable")
	}

	return utils.OK(c, fiber.Map{"status": "ready"})
}
