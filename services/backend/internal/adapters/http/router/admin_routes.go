package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/services"
)

// RegisterAdminRoutes mounts isolated admin authentication and platform admin routes under /v1/admin.
func RegisterAdminRoutes(
	v1 fiber.Router,
	h *handler.AdminAuthHandler,
	adminSvc *services.AdminAuthService,
	authLimiter fiber.Handler,
) {
	if h == nil || adminSvc == nil {
		return
	}

	adminAuth := v1.Group("/admin/auth")
	adminAuth.Post("/login", authLimiter, h.Login)
	adminAuth.Post("/logout", h.Logout)
	adminAuth.Get("/me", middleware.RequireAdmin(adminSvc), h.Me)
}
