package middleware

import (
	"slices"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/models"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/utils"
)

const (
	UserSessionCookie  = "biolynq_sid"
	AdminSessionCookie = "biolynq_admin_sid"

	userPrincipalLocal  = "user_principal"
	adminPrincipalLocal = "admin_principal"
)

// ExtractToken reads a session token from the given cookie or Authorization: Bearer header.
func ExtractToken(c *fiber.Ctx, cookieName string) string {
	if tok := strings.TrimSpace(c.Cookies(cookieName)); tok != "" {
		return tok
	}
	authz := c.Get(fiber.HeaderAuthorization)
	if len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
		return strings.TrimSpace(authz[7:])
	}
	return ""
}

// RequireUser authenticates a creator/user session and attaches UserPrincipal to c.Locals.
func RequireUser(authSvc *authsvc.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := ExtractToken(c, UserSessionCookie)
		principal, err := authSvc.Authenticate(c.UserContext(), token)
		if err != nil {
			return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
		}
		c.Locals(userPrincipalLocal, principal)
		return c.Next()
	}
}

// RequireAdmin authenticates an admin session and optionally enforces allowed AdminRoles.
func RequireAdmin(adminSvc *authsvc.AdminAuthService, allowedRoles ...models.AdminRole) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := ExtractToken(c, AdminSessionCookie)
		principal, err := adminSvc.Authenticate(c.UserContext(), token)
		if err != nil {
			return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "admin authentication required")
		}
		if len(allowedRoles) > 0 && !slices.Contains(allowedRoles, principal.Role) {
			return utils.FailMessage(c, fiber.StatusForbidden, "FORBIDDEN", "insufficient admin permissions")
		}
		c.Locals(adminPrincipalLocal, principal)
		return c.Next()
	}
}

// UserFromCtx retrieves the authenticated UserPrincipal from Fiber locals.
func UserFromCtx(c *fiber.Ctx) (*authsvc.UserPrincipal, bool) {
	p, ok := c.Locals(userPrincipalLocal).(*authsvc.UserPrincipal)
	return p, ok && p != nil
}

// AdminFromCtx retrieves the authenticated AdminPrincipal from Fiber locals.
func AdminFromCtx(c *fiber.Ctx) (*authsvc.AdminPrincipal, bool) {
	p, ok := c.Locals(adminPrincipalLocal).(*authsvc.AdminPrincipal)
	return p, ok && p != nil
}
