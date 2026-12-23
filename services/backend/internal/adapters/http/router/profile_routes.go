package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/services"
)

// RegisterProfileRoutes mounts creator profile management and public bio page routes.
func RegisterProfileRoutes(
	v1 fiber.Router,
	h *handler.ProfileHandler,
	authSvc *services.AuthService,
) {
	if h == nil {
		return
	}

	if authSvc != nil {
		profile := v1.Group("/profile", middleware.RequireUser(authSvc))
		profile.Get("/", h.GetMe)
		profile.Patch("/", h.UpdateMe)
	}

	public := v1.Group("/public/profiles")
	public.Get("/:username", h.GetPublic)
}
