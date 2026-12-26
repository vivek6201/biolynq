package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

// RegisterAdminRoutes mounts isolated admin authentication and platform admin routes under /v1/admin.
func RegisterAdminRoutes(
	v1 fiber.Router,
	authHandler *handler.AdminAuthHandler,
	consoleHandler *handler.AdminConsoleHandler,
	adminSvc *authsvc.AdminAuthService,
	authLimiter fiber.Handler,
) {
	if authHandler == nil || adminSvc == nil {
		return
	}

	adminAuth := v1.Group("/admin/auth")
	adminAuth.Post("/login", authLimiter, authHandler.Login)
	adminAuth.Post("/logout", authHandler.Logout)
	adminAuth.Get("/me", middleware.RequireAdmin(adminSvc), authHandler.Me)
	adminAuth.Post("/change-password", middleware.RequireAdmin(adminSvc), authHandler.ChangePassword)

	if consoleHandler != nil {
		admin := v1.Group("/admin", middleware.RequireAdmin(adminSvc))
		admin.Get("/users", consoleHandler.ListUsers)
		admin.Get("/users/:id", consoleHandler.GetUser)
		admin.Patch("/users/:id/status", consoleHandler.UpdateUserStatus)
		admin.Get("/links", consoleHandler.ListLinks)
		admin.Patch("/links/:type/:id/disable", consoleHandler.SetLinkStatus)
		admin.Get("/admins", consoleHandler.ListAdmins)
		admin.Post("/admins", consoleHandler.CreateAdmin)
		admin.Patch("/admins/:id", consoleHandler.UpdateAdmin)
		admin.Get("/audit-logs", consoleHandler.ListAuditLogs)
	}
}
