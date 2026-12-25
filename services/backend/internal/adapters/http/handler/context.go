package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// ClientMeta extracts device and network metadata from an incoming Fiber request.
func ClientMeta(c *fiber.Ctx) authsvc.ClientMeta {
	did := strings.Clone(strings.TrimSpace(c.Cookies(middleware.DeviceCookieName)))
	// Strip the ".<hmac-sig>" suffix from signed biolynq_did cookies so only the UUID (<=64 chars) is stored.
	if id, _, hasSig := strings.Cut(did, "."); hasSig && id != "" {
		did = id
	}
	if did == "" {
		did = strings.Clone(strings.TrimSpace(c.Get("X-Device-ID")))
	}
	if len(did) > 64 {
		did = did[:64]
	}
	return authsvc.ClientMeta{
		DeviceID:   did,
		DeviceName: strings.Clone(strings.TrimSpace(c.Get("X-Device-Name"))),
		IPAddress:  strings.Clone(c.IP()),
		UserAgent:  strings.Clone(c.Get(fiber.HeaderUserAgent)),
	}
}

// SetSessionCookie writes an HttpOnly, SameSite=Lax session cookie.
func SetSessionCookie(c *fiber.Ctx, name, value string, expiresAt time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		Expires:  expiresAt,
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Lax",
	})
}

// ClearSessionCookie expires a session cookie immediately.
func ClearSessionCookie(c *fiber.Ctx, name string) {
	c.Cookie(&fiber.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Lax",
	})
}

// MapAuthError translates domain auth errors into consistent HTTP error responses.
func MapAuthError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, shared.ErrInvalidInput):
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, shared.ErrUsernameNotAvailable), errors.Is(err, shared.ErrEmailOrUsernameTaken):
		return utils.FailMessage(c, fiber.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, shared.ErrInvalidCredentials):
		return utils.FailMessage(c, fiber.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error())
	case errors.Is(err, shared.ErrAccountSuspended):
		return utils.FailMessage(c, fiber.StatusForbidden, "ACCOUNT_SUSPENDED", err.Error())
	default:
		return utils.FailMessage(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "authentication failed")
	}
}
