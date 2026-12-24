package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/utils"
)

// AuthHandler serves creator/user authentication endpoints.
type AuthHandler struct {
	users *authsvc.AuthService
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(users *authsvc.AuthService) *AuthHandler {
	return &AuthHandler{users: users}
}

type registerRequest struct {
	Email       string `json:"email" validate:"required,email,max=255"`
	Password    string `json:"password" validate:"required,min=8,max=128"`
	Username    string `json:"username" validate:"required,username"`
	DisplayName string `json:"display_name" validate:"omitempty,max=120"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// Register creates a new creator account, profile, and session cookie.
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[registerRequest](c)
	if !ok {
		return nil
	}

	res, err := h.users.Register(c.UserContext(), authsvc.RegisterInput{
		Email:       req.Email,
		Password:    req.Password,
		Username:    req.Username,
		DisplayName: req.DisplayName,
	}, ClientMeta(c))
	if err != nil {
		return MapAuthError(c, err)
	}

	SetSessionCookie(c, middleware.UserSessionCookie, res.RawToken, res.ExpiresAt)
	return utils.Created(c, fiber.Map{
		"user": fiber.Map{
			"id":       res.User.ID,
			"email":    res.User.Email,
			"status":   res.User.Status,
			"username": res.User.Profile.Username,
		},
		"expires_at": res.ExpiresAt,
	})
}

// Login authenticates a creator and issues a session cookie.
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[loginRequest](c)
	if !ok {
		return nil
	}

	res, err := h.users.Login(c.UserContext(), authsvc.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	}, ClientMeta(c))
	if err != nil {
		return MapAuthError(c, err)
	}

	username := ""
	if res.User.Profile != nil {
		username = res.User.Profile.Username
	}
	SetSessionCookie(c, middleware.UserSessionCookie, res.RawToken, res.ExpiresAt)
	return utils.OK(c, fiber.Map{
		"user": fiber.Map{
			"id":       res.User.ID,
			"email":    res.User.Email,
			"status":   res.User.Status,
			"username": username,
		},
		"expires_at": res.ExpiresAt,
	})
}

// Logout revokes the current user session and clears the cookie.
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	tok := middleware.ExtractToken(c, middleware.UserSessionCookie)
	if err := h.users.Logout(c.UserContext(), tok); err != nil {
		return utils.FailMessage(c, fiber.StatusInternalServerError, "LOGOUT_FAILED", "failed to revoke session")
	}
	ClearSessionCookie(c, middleware.UserSessionCookie)
	return utils.OK(c, fiber.Map{"logged_out": true})
}

// LogoutAll revokes all active sessions for the authenticated user.
func (h *AuthHandler) LogoutAll(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	if err := h.users.LogoutAll(c.UserContext(), principal.UserID); err != nil {
		return utils.FailMessage(c, fiber.StatusInternalServerError, "LOGOUT_ALL_FAILED", "failed to revoke sessions")
	}
	ClearSessionCookie(c, middleware.UserSessionCookie)
	return utils.OK(c, fiber.Map{"logged_out_all": true})
}

// Me returns the currently authenticated user principal.
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	return utils.OK(c, principal)
}
