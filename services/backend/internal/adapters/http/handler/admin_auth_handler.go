package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/shared"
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
	req, ok := utils.ParseAndValidate[authsvc.LoginInput](c)
	if !ok {
		return nil
	}

	res, err := h.admins.Login(c.UserContext(), *req, ClientMeta(c))
	if err != nil {
		return MapAuthError(c, err)
	}

	SetSessionCookie(c, middleware.AdminSessionCookie, res.RawToken, res.ExpiresAt)
	return utils.OK(c, fiber.Map{
		"admin": fiber.Map{
			"id":                   res.Admin.ID,
			"email":                res.Admin.Email,
			"name":                 res.Admin.Name,
			"role":                 res.Admin.Role,
			"must_change_password": res.Admin.MustChangePassword,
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

// ChangePassword updates the authenticated admin's password and clears must_change_password.
func (h *AdminAuthHandler) ChangePassword(c *fiber.Ctx) error {
	principal, ok := middleware.AdminFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "admin authentication required")
	}
	req, ok := utils.ParseAndValidate[authsvc.AdminChangePasswordInput](c)
	if !ok {
		return nil
	}
	tok := middleware.ExtractToken(c, middleware.AdminSessionCookie)
	if err := h.admins.ChangePassword(c.UserContext(), tok, principal, *req); err != nil {
		if errors.Is(err, shared.ErrInvalidCredentials) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_PASSWORD", "current password is incorrect")
		}
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", "new password must be different from current password")
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "PASSWORD_CHANGE_FAILED", "failed to update password")
	}
	return utils.OK(c, fiber.Map{"updated": true})
}

// Me returns the currently authenticated admin principal.
func (h *AdminAuthHandler) Me(c *fiber.Ctx) error {
	principal, ok := middleware.AdminFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "admin authentication required")
	}
	return utils.OK(c, principal)
}
