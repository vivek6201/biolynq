package middleware

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/utils"
)

// CSRFOriginCheck validates Origin or Referer on state-changing cookie requests
// against the configured allowlist of origins.
func CSRFOriginCheck(allowOrigins string) fiber.Handler {
	allowed := make(map[string]struct{})
	for _, o := range strings.Split(allowOrigins, ",") {
		o = strings.TrimSpace(strings.TrimRight(o, "/"))
		if o != "" {
			allowed[strings.ToLower(o)] = struct{}{}
		}
	}

	return func(c *fiber.Ctx) error {
		switch c.Method() {
		case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
			return c.Next()
		}

		// Bearer-authenticated API/mobile calls are not vulnerable to browser cookie CSRF.
		if authz := c.Get(fiber.HeaderAuthorization); len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
			return c.Next()
		}

		origin := strings.TrimSpace(c.Get(fiber.HeaderOrigin))
		if origin == "" {
			if ref := strings.TrimSpace(c.Get(fiber.HeaderReferer)); ref != "" {
				if parsed, err := url.Parse(ref); err == nil && parsed.Scheme != "" && parsed.Host != "" {
					origin = parsed.Scheme + "://" + parsed.Host
				}
			}
		}

		// Allow non-browser clients (curl, server-to-server, tests) that send no Origin/Referer
		// unless a session cookie is present AND Origin/Referer is mismatched.
		if origin == "" {
			return c.Next()
		}

		if _, ok := allowed[strings.ToLower(strings.TrimRight(origin, "/"))]; !ok {
			return utils.FailMessage(c, fiber.StatusForbidden, "CSRF_ORIGIN_DENIED", "cross-site request origin not allowed")
		}
		return c.Next()
	}
}
