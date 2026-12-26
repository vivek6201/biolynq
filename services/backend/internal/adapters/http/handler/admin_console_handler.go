package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	adminrepo "github.com/vivek6201/biolynq/internal/repository/admin"
	adminsvc "github.com/vivek6201/biolynq/internal/services/admin"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// AdminConsoleHandler serves privileged user, link moderation, and audit log endpoints.
type AdminConsoleHandler struct {
	console *adminsvc.ConsoleService
}

// NewAdminConsoleHandler constructs an AdminConsoleHandler.
func NewAdminConsoleHandler(console *adminsvc.ConsoleService) *AdminConsoleHandler {
	return &AdminConsoleHandler{console: console}
}

func queryInt(c *fiber.Ctx, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

// ListUsers returns paginated creator accounts with search and status filters.
func (h *AdminConsoleHandler) ListUsers(c *fiber.Ctx) error {
	res, err := h.console.ListUsers(c.UserContext(), adminrepo.ListUsersFilter{
		Page:   queryInt(c, "page", 1),
		Limit:  queryInt(c, "limit", 20),
		Query:  c.Query("q"),
		Status: c.Query("status"),
	})
	if err != nil {
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ADMIN_USERS_ERROR", "failed to load users")
	}
	return utils.OK(c, res)
}

// UpdateUserStatus suspends or reactivates a creator account.
func (h *AdminConsoleHandler) UpdateUserStatus(c *fiber.Ctx) error {
	actor, ok := middleware.AdminFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "admin authentication required")
	}
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}
	req, ok := utils.ParseAndValidate[adminsvc.UpdateUserStatusInput](c)
	if !ok {
		return nil
	}

	if err := h.console.SetUserStatus(c.UserContext(), actor, c.IP(), userID, *req); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "USER_NOT_FOUND", "user not found")
		}
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", "invalid status")
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "USER_STATUS_ERROR", "failed to update user status")
	}
	return utils.OK(c, fiber.Map{"id": userID, "status": req.Status})
}

// ListLinks returns paginated bio links and short links for moderation.
func (h *AdminConsoleHandler) ListLinks(c *fiber.Ctx) error {
	res, err := h.console.ListLinks(c.UserContext(), adminrepo.ListLinksFilter{
		Page:   queryInt(c, "page", 1),
		Limit:  queryInt(c, "limit", 20),
		Type:   c.Query("type", "all"),
		Status: c.Query("status", "all"),
		Query:  c.Query("q"),
	})
	if err != nil {
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ADMIN_LINKS_ERROR", "failed to load links")
	}
	return utils.OK(c, res)
}

// SetLinkStatus enables or disables a bio link or short link.
func (h *AdminConsoleHandler) SetLinkStatus(c *fiber.Ctx) error {
	actor, ok := middleware.AdminFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "admin authentication required")
	}
	linkType := c.Params("type")
	linkID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid link id")
	}
	req, ok := utils.ParseAndValidate[adminsvc.UpdateLinkStatusInput](c)
	if !ok {
		return nil
	}

	if err := h.console.SetLinkActive(c.UserContext(), actor, c.IP(), linkType, linkID, *req); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "LINK_NOT_FOUND", "link not found")
		}
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_TYPE", "type must be bio_link or short_link")
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "LINK_STATUS_ERROR", "failed to update link status")
	}
	return utils.OK(c, fiber.Map{"id": linkID, "type": linkType, "is_active": req.IsActive})
}

// GetUser returns the full moderation snapshot for a single creator.
func (h *AdminConsoleHandler) GetUser(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}
	detail, err := h.console.GetUserDetail(c.UserContext(), userID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "USER_NOT_FOUND", "user not found")
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ADMIN_USER_ERROR", "failed to load user detail")
	}
	return utils.OK(c, detail)
}

// ListAdmins returns all internal administrator accounts (admin or super_admin only).
func (h *AdminConsoleHandler) ListAdmins(c *fiber.Ctx) error {
	actor, ok := middleware.AdminFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "admin authentication required")
	}
	if actor.Role != models.AdminRoleAdmin && actor.Role != models.AdminRoleSuperAdmin {
		return utils.FailMessage(c, fiber.StatusForbidden, "FORBIDDEN", "admin or super_admin role required")
	}
	admins, err := h.console.ListAdmins(c.UserContext())
	if err != nil {
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ADMIN_LIST_ERROR", "failed to load admins")
	}
	return utils.OK(c, admins)
}

// CreateAdmin creates a new administrator account (super_admin only).
func (h *AdminConsoleHandler) CreateAdmin(c *fiber.Ctx) error {
	actor, ok := middleware.AdminFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "admin authentication required")
	}
	if actor.Role != models.AdminRoleSuperAdmin {
		return utils.FailMessage(c, fiber.StatusForbidden, "FORBIDDEN", "super_admin role required")
	}
	req, ok := utils.ParseAndValidate[adminsvc.CreateAdminInput](c)
	if !ok {
		return nil
	}
	created, err := h.console.CreateAdmin(c.UserContext(), actor, c.IP(), *req)
	if err != nil {
		return utils.FailMessage(c, fiber.StatusConflict, "ADMIN_CREATE_ERROR", "failed to create admin (email may already exist)")
	}
	return utils.OK(c, created)
}

// UpdateAdmin updates an admin's name, role, or status (super_admin only).
func (h *AdminConsoleHandler) UpdateAdmin(c *fiber.Ctx) error {
	actor, ok := middleware.AdminFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "admin authentication required")
	}
	if actor.Role != models.AdminRoleSuperAdmin {
		return utils.FailMessage(c, fiber.StatusForbidden, "FORBIDDEN", "super_admin role required")
	}
	targetID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid admin id")
	}
	req, ok := utils.ParseAndValidate[adminsvc.UpdateAdminInput](c)
	if !ok {
		return nil
	}
	updated, err := h.console.UpdateAdmin(c.UserContext(), actor, c.IP(), targetID, *req)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "ADMIN_NOT_FOUND", "admin not found")
		}
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", "cannot suspend or demote your own super_admin account")
		}
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ADMIN_UPDATE_ERROR", "failed to update admin")
	}
	return utils.OK(c, updated)
}

// ListAuditLogs returns paginated admin audit logs.
func (h *AdminConsoleHandler) ListAuditLogs(c *fiber.Ctx) error {
	res, err := h.console.ListAuditLogs(c.UserContext(), adminrepo.ListAuditLogsFilter{
		Page:       queryInt(c, "page", 1),
		Limit:      queryInt(c, "limit", 25),
		Action:     c.Query("action"),
		TargetType: c.Query("target_type"),
	})
	if err != nil {
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ADMIN_AUDIT_ERROR", "failed to load audit logs")
	}
	return utils.OK(c, res)
}
