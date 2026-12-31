package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

// RegisterAuthRoutes mounts creator/user authentication routes under /v1/auth.
func RegisterAuthRoutes(
	v1 fiber.Router,
	h *handler.AuthHandler,
	authSvc *authsvc.AuthService,
	authLimiter fiber.Handler,
) {
	if h == nil || authSvc == nil {
		return
	}

	auth := v1.Group("/auth")
	auth.Post("/register", authLimiter, h.Register)
	auth.Post("/login", authLimiter, h.Login)
	auth.Post("/otp/request", authLimiter, h.RequestOTP)
	auth.Post("/otp/verify", authLimiter, h.VerifyOTP)
	auth.Post("/forgot-password", authLimiter, h.ForgotPassword)
	auth.Post("/reset-password", authLimiter, h.ResetPassword)
	auth.Post("/logout", h.Logout)
	auth.Post("/logout-all", middleware.RequireUser(authSvc), h.LogoutAll)
	auth.Get("/me", middleware.RequireUser(authSvc), h.Me)
	auth.Get("/sessions", middleware.RequireUser(authSvc), h.ListSessions)
	auth.Delete("/sessions/:id", middleware.RequireUser(authSvc), h.RevokeSession)
	auth.Post("/change-password", middleware.RequireUser(authSvc), h.ChangePassword)
	auth.Post("/verify-email", authLimiter, middleware.RequireUser(authSvc), h.VerifyEmail)
	auth.Post("/resend-verification", authLimiter, middleware.RequireUser(authSvc), h.ResendVerification)
	auth.Delete("/account", middleware.RequireUser(authSvc), h.DeleteAccount)
}
