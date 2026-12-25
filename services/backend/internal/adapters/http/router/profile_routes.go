package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

// RegisterProfileRoutes mounts creator profile management and public bio page routes.
func RegisterProfileRoutes(
	v1 fiber.Router,
	h *handler.ProfileHandler,
	authSvc *authsvc.AuthService,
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
	public.Get("/sitemap", h.ListPublicUsernames)
	public.Get("/check-username", h.CheckUsername)
	public.Get("/:username", h.GetPublic)
}
