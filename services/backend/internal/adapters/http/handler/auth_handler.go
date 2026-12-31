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
			"id":             res.User.ID,
			"email":          res.User.Email,
			"status":         res.User.Status,
			"username":       username,
			"email_verified": res.User.EmailVerifiedAt != nil,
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
			"id":             res.User.ID,
			"email":          res.User.Email,
			"status":         res.User.Status,
			"username":       username,
			"email_verified": res.User.EmailVerifiedAt != nil,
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

type verifyEmailRequest struct {
	Code string `json:"code" validate:"required,len=6,numeric"`
}

// VerifyEmail confirms the authenticated user's email address using a 6-digit code.
func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	req, ok := utils.ParseAndValidate[verifyEmailRequest](c)
	if !ok {
		return nil
	}
	tok := middleware.ExtractToken(c, middleware.UserSessionCookie)
	if err := h.users.VerifyEmail(c.UserContext(), principal.UserID, tok, req.Code); err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_CODE", err.Error())
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "VERIFY_FAILED", "failed to verify email")
	}
	return utils.OK(c, fiber.Map{"verified": true})
}

type requestOTPRequest struct {
	Email string `json:"email" validate:"required,email,max=255"`
}

type verifyOTPRequest struct {
	Email string `json:"email" validate:"required,email,max=255"`
	Code  string `json:"code" validate:"required,len=6,numeric"`
}

// RequestOTP sends a 6-digit passwordless login code to the given email address.
func (h *AuthHandler) RequestOTP(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[requestOTPRequest](c)
	if !ok {
		return nil
	}
	if err := h.users.RequestEmailOTP(c.UserContext(), req.Email); err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "OTP_REQUEST_FAILED", "failed to send login code")
	}
	return utils.OK(c, fiber.Map{"sent": true})
}

// VerifyOTP verifies a 6-digit login code, creates the user if new, and issues a session cookie.
func (h *AuthHandler) VerifyOTP(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[verifyOTPRequest](c)
	if !ok {
		return nil
	}
	res, err := h.users.VerifyEmailOTP(c.UserContext(), req.Email, req.Code, ClientMeta(c))
	if err != nil {
		switch {
		case errors.Is(err, shared.ErrInvalidInput):
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_CODE", err.Error())
		case errors.Is(err, shared.ErrAccountSuspended):
			return MapAuthError(c, err)
		default:
			return utils.FailMessage(c, fiber.StatusInternalServerError, "OTP_VERIFY_FAILED", "failed to verify login code")
		}
	}

	username := ""
	if res.User.Profile != nil {
		username = res.User.Profile.Username
	}
	SetSessionCookie(c, middleware.UserSessionCookie, res.RawToken, res.ExpiresAt)
	return utils.OK(c, fiber.Map{
		"user": fiber.Map{
			"id":             res.User.ID,
			"email":          res.User.Email,
			"status":         res.User.Status,
			"username":       username,
			"email_verified": res.User.EmailVerifiedAt != nil,
		},
		"expires_at": res.ExpiresAt,
	})
}

type forgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email,max=255"`
}

type resetPasswordRequest struct {
	Email       string `json:"email" validate:"required,email,max=255"`
	Code        string `json:"code" validate:"required,len=6,numeric"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=128"`
}

// ForgotPassword dispatches a 6-digit password reset code & link if the account exists.
func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[forgotPasswordRequest](c)
	if !ok {
		return nil
	}
	if err := h.users.RequestPasswordReset(c.UserContext(), req.Email); err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "RESET_REQUEST_FAILED", "failed to request password reset")
	}
	return utils.OK(c, fiber.Map{"sent": true})
}

// ResetPassword verifies the reset code, updates the password, and revokes all active sessions.
func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[resetPasswordRequest](c)
	if !ok {
		return nil
	}
	if err := h.users.ResetPassword(c.UserContext(), req.Email, req.Code, req.NewPassword); err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_RESET", err.Error())
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "RESET_FAILED", "failed to reset password")
	}
	return utils.OK(c, fiber.Map{"reset": true})
}

// ResendVerification sends a fresh 6-digit email verification code to the authenticated user.
func (h *AuthHandler) ResendVerification(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	if err := h.users.SendVerificationEmail(c.UserContext(), principal.UserID); err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "RESEND_UNAVAILABLE", err.Error())
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "RESEND_FAILED", "failed to send verification email")
	}
	return utils.OK(c, fiber.Map{"sent": true})
}

// DeleteAccount records explicit confirmation and soft-deletes the authenticated user's account.
func (h *AuthHandler) DeleteAccount(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	req, ok := utils.ParseAndValidate[authsvc.DeleteAccountInput](c)
	if !ok {
		return nil
	}
	if err := h.users.DeleteAccount(c.UserContext(), principal.UserID, *req, ClientMeta(c)); err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_CONFIRMATION", err.Error())
		}
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "NOT_FOUND", "account not found")
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "DELETE_ACCOUNT_FAILED", "failed to delete account")
	}
	ClearSessionCookie(c, middleware.UserSessionCookie)
	return utils.OK(c, fiber.Map{"deleted": true})
}
