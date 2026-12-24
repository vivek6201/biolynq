package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/utils"
)

// AdminAuthHandler serves isolated administrator authentication endpoints.
type AdminAuthHandler struct {
	admins *authsvc.AdminAuthService
}

// NewAdminAuthHandler constructs an AdminAuthHandler.
func NewAdminAuthHandler(admins *authsvc.AdminAuthService) *AdminAuthHandler {
	return &AdminAuthHandler{admins: admins}
}

// Login authenticates an internal admin and issues an isolated admin session cookie.
func (h *AdminAuthHandler) Login(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[loginRequest](c)
	if !ok {
		return nil
	}

	res, err := h.admins.Login(c.UserContext(), authsvc.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	}, ClientMeta(c))
	if err != nil {
		return MapAuthError(c, err)
	}

	SetSessionCookie(c, middleware.AdminSessionCookie, res.RawToken, res.ExpiresAt)
	return utils.OK(c, fiber.Map{
		"admin": fiber.Map{
			"id":    res.Admin.ID,
			"email": res.Admin.Email,
			"name":  res.Admin.Name,
			"role":  res.Admin.Role,
		},
		"expires_at": res.ExpiresAt,
	})
}

// Logout revokes the current admin session and clears the admin cookie.
func (h *AdminAuthHandler) Logout(c *fiber.Ctx) error {
	tok := middleware.ExtractToken(c, middleware.AdminSessionCookie)
	if err := h.admins.Logout(c.UserContext(), tok); err != nil {
		return utils.FailMessage(c, fiber.StatusInternalServerError, "LOGOUT_FAILED", "failed to revoke admin session")
	}
	ClearSessionCookie(c, middleware.AdminSessionCookie)
	return utils.OK(c, fiber.Map{"logged_out": true})
}

// Me returns the currently authenticated admin principal.
func (h *AdminAuthHandler) Me(c *fiber.Ctx) error {
	principal, ok := middleware.AdminFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "admin authentication required")
	}
	return utils.OK(c, principal)
}
