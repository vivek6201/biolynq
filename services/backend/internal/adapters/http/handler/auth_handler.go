package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/shared"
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

// Register creates a new creator account, profile, and session cookie.
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[authsvc.RegisterInput](c)
	if !ok {
		return nil
	}

	res, err := h.users.Register(c.UserContext(), *req, ClientMeta(c))
	if err != nil {
		return MapAuthError(c, err)
	}

	username := ""
	if res.User.Profile != nil {
		username = res.User.Profile.Username
	}
	SetSessionCookie(c, middleware.UserSessionCookie, res.RawToken, res.ExpiresAt)
	return utils.Created(c, fiber.Map{
		"user": fiber.Map{
			"id":       res.User.ID,
			"email":    res.User.Email,
			"status":   res.User.Status,
			"username": username,
		},
		"expires_at": res.ExpiresAt,
	})
}

// Login authenticates a creator and issues a session cookie.
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[authsvc.LoginInput](c)
	if !ok {
		return nil
	}

	res, err := h.users.Login(c.UserContext(), *req, ClientMeta(c))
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

// ListSessions lists active device sessions for the authenticated user.
func (h *AuthHandler) ListSessions(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	sessions, err := h.users.ListSessions(c.UserContext(), principal.UserID, principal.SessionID)
	if err != nil {
		return utils.FailMessage(c, fiber.StatusInternalServerError, "SESSIONS_FAILED", "failed to load sessions")
	}
	return utils.OK(c, sessions)
}

// RevokeSession revokes a specific device session owned by the authenticated user.
func (h *AuthHandler) RevokeSession(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	sessionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid session id")
	}
	if err := h.users.RevokeSession(c.UserContext(), principal.UserID, sessionID); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "SESSION_NOT_FOUND", "session not found")
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "REVOKE_FAILED", "failed to revoke session")
	}
	if sessionID == principal.SessionID {
		ClearSessionCookie(c, middleware.UserSessionCookie)
	}
	return utils.OK(c, fiber.Map{"revoked": true, "session_id": sessionID})
}

// ChangePassword updates the authenticated user's password and revokes other active sessions.
func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	req, ok := utils.ParseAndValidate[authsvc.ChangePasswordInput](c)
	if !ok {
		return nil
	}
	revokedCount, err := h.users.ChangePassword(c.UserContext(), principal.UserID, principal.SessionID, *req)
	if err != nil {
		switch {
		case errors.Is(err, shared.ErrInvalidCredentials):
			return utils.FailMessage(c, fiber.StatusUnauthorized, "INVALID_PASSWORD", "current password is incorrect")
		case errors.Is(err, shared.ErrInvalidInput):
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		default:
			return utils.FailMessage(c, fiber.StatusInternalServerError, "PASSWORD_CHANGE_FAILED", "failed to update password")
		}
	}
	return utils.OK(c, fiber.Map{"changed": true, "revoked_other_sessions": revokedCount})
}
