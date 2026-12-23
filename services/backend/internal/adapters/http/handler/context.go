package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/services"
	"github.com/vivek6201/biolynq/internal/utils"
)

// ClientMeta extracts device and network metadata from an incoming Fiber request.
func ClientMeta(c *fiber.Ctx) services.ClientMeta {
	did := strings.TrimSpace(c.Cookies(middleware.DeviceCookieName))
	if did == "" {
		did = strings.TrimSpace(c.Get("X-Device-ID"))
	}
	return services.ClientMeta{
		DeviceID:   did,
		DeviceName: strings.TrimSpace(c.Get("X-Device-Name")),
		IPAddress:  c.IP(),
		UserAgent:  c.Get(fiber.HeaderUserAgent),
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
	case errors.Is(err, services.ErrInvalidInput):
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, services.ErrUsernameNotAvailable), errors.Is(err, services.ErrEmailOrUsernameTaken):
		return utils.FailMessage(c, fiber.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, services.ErrInvalidCredentials):
		return utils.FailMessage(c, fiber.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error())
	case errors.Is(err, services.ErrAccountSuspended):
		return utils.FailMessage(c, fiber.StatusForbidden, "ACCOUNT_SUSPENDED", err.Error())
	default:
		return utils.FailMessage(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "authentication failed")
	}
}
