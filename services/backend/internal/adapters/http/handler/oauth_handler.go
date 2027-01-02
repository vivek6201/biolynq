package handler

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/adapters/oauth"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/shared"
)

const (
	oauthStateCookie = "biolynq_oauth_state"
	oauthNextCookie  = "biolynq_oauth_next"
)

// OAuthHandler handles external OAuth2 sign-in flows (Google, GitHub, etc.).
type OAuthHandler struct {
	registry *oauth.Registry
	users    *authsvc.AuthService
	appURL   string
}

// NewOAuthHandler constructs an OAuthHandler.
func NewOAuthHandler(registry *oauth.Registry, users *authsvc.AuthService, appURL string) *OAuthHandler {
	base := strings.TrimRight(strings.TrimSpace(appURL), "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	return &OAuthHandler{
		registry: registry,
		users:    users,
		appURL:   base,
	}
}

// Begin starts an OAuth2 authorization code flow by setting a CSRF state cookie
// and redirecting the browser to the provider's consent screen.
func (h *OAuthHandler) Begin(c *fiber.Ctx) error {
	provider, ok := h.registry.Get(c.Params("provider"))
	if !ok {
		return c.Redirect(h.loginErrorURL("unsupported_provider"), fiber.StatusFound)
	}

	rawState := make([]byte, 24)
	if _, err := rand.Read(rawState); err != nil {
		return c.Redirect(h.loginErrorURL("oauth_init_failed"), fiber.StatusFound)
	}
	state := hex.EncodeToString(rawState)

	c.Cookie(&fiber.Cookie{
		Name:     oauthStateCookie,
		Value:    state,
		Path:     "/",
		Expires:  time.Now().UTC().Add(10 * time.Minute),
		HTTPOnly: true,
		Secure:   strings.EqualFold(os.Getenv("ENV"), "production"),
		SameSite: "Lax",
	})

	if nextPath := sanitizeOAuthNext(c.Query("next")); nextPath != "" {
		c.Cookie(&fiber.Cookie{
			Name:     oauthNextCookie,
			Value:    nextPath,
			Path:     "/",
			Expires:  time.Now().UTC().Add(10 * time.Minute),
			HTTPOnly: true,
			Secure:   strings.EqualFold(os.Getenv("ENV"), "production"),
			SameSite: "Lax",
		})
	} else {
		clearOAuthCookie(c, oauthNextCookie)
	}

	return c.Redirect(provider.AuthURL(state), fiber.StatusFound)
}

// Callback validates the OAuth CSRF state, exchanges the authorization code,
// signs in / links / provisions the user, and redirects to the dashboard.
func (h *OAuthHandler) Callback(c *fiber.Ctx) error {
	providerName := c.Params("provider")
	provider, ok := h.registry.Get(providerName)
	if !ok {
		return c.Redirect(h.loginErrorURL("unsupported_provider"), fiber.StatusFound)
	}

	expectedState := c.Cookies(oauthStateCookie)
	receivedState := c.Query("state")
	nextPath := sanitizeOAuthNext(c.Cookies(oauthNextCookie))
	clearOAuthCookie(c, oauthStateCookie)
	clearOAuthCookie(c, oauthNextCookie)

	if expectedState == "" || receivedState == "" || subtle.ConstantTimeCompare([]byte(expectedState), []byte(receivedState)) != 1 {
		return c.Redirect(h.loginErrorURL("invalid_state"), fiber.StatusFound)
	}
	if errParam := c.Query("error"); errParam != "" {
		return c.Redirect(h.loginErrorURL("access_denied"), fiber.StatusFound)
	}
	code := c.Query("code")
	if code == "" {
		return c.Redirect(h.loginErrorURL("missing_code"), fiber.StatusFound)
	}

	profile, err := provider.Exchange(c.UserContext(), code)
	if err != nil {
		slog.Warn("oauth exchange failed", "provider", providerName, "error", err)
		return c.Redirect(h.loginErrorURL("oauth_exchange_failed"), fiber.StatusFound)
	}

	res, err := h.users.LoginOrCreateOAuth(c.UserContext(), profile, ClientMeta(c))
	if err != nil {
		slog.Warn("oauth login failed", "provider", providerName, "error", err)
		code := "oauth_login_failed"
		if errors.Is(err, shared.ErrAccountSuspended) {
			code = "account_suspended"
		} else if errors.Is(err, shared.ErrUnauthenticated) {
			code = "account_deleted"
		}
		return c.Redirect(h.loginErrorURL(code), fiber.StatusFound)
	}

	SetSessionCookie(c, middleware.UserSessionCookie, res.RawToken, res.ExpiresAt)
	if nextPath == "" {
		nextPath = "/dashboard"
	}
	return c.Redirect(h.appURL+nextPath, fiber.StatusFound)
}

func (h *OAuthHandler) loginErrorURL(code string) string {
	return h.appURL + "/login?error=" + url.QueryEscape(code)
}

func clearOAuthCookie(c *fiber.Ctx, name string) {
	c.Cookie(&fiber.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HTTPOnly: true,
		Secure:   strings.EqualFold(os.Getenv("ENV"), "production"),
		SameSite: "Lax",
	})
}

func sanitizeOAuthNext(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > 512 {
		return ""
	}
	if !strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, "//") || strings.Contains(trimmed, "\\") {
		return ""
	}
	if strings.ContainsAny(trimmed, "\r\n") {
		return ""
	}
	return trimmed
}
