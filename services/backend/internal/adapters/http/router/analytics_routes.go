package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

// RegisterAnalyticsRoutes mounts creator analytics routes under /v1/analytics
// and platform-wide admin analytics routes under /v1/admin/analytics.
func RegisterAnalyticsRoutes(
	v1 fiber.Router,
	h *handler.AnalyticsHandler,
	authSvc *authsvc.AuthService,
	adminSvc *authsvc.AdminAuthService,
) {
	if h == nil {
		return
	}

	if authSvc != nil {
		creator := v1.Group("/analytics", middleware.RequireUser(authSvc))
		creator.Get("/overview", h.GetOwnerOverview)
		creator.Get("/profile", h.GetProfileAnalytics)
		creator.Get("/links/:targetType/:id", h.GetLinkAnalytics)
	}

	if adminSvc != nil {
		admin := v1.Group("/admin/analytics", middleware.RequireAdmin(adminSvc))
		admin.Get("/overview", h.GetAdminOverview)
		admin.Get("/top-links", h.GetAdminTopLinks)
	}
}
