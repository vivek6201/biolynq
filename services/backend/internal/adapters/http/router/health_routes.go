package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
)

// RegisterHealthRoutes mounts liveness and readiness probe endpoints.
func RegisterHealthRoutes(app fiber.Router, h *handler.HealthHandler) {
	if h == nil {
		return
	}
	app.Get("/healthz", h.Liveness)
	app.Get("/readyz", h.Readiness)
}
