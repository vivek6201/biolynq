package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	analyticssvc "github.com/vivek6201/biolynq/internal/services/analytics"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// AnalyticsHandler serves creator and admin analytics HTTP endpoints.
type AnalyticsHandler struct {
	analytics *analyticssvc.AnalyticsService
}

// NewAnalyticsHandler constructs an AnalyticsHandler.
func NewAnalyticsHandler(analytics *analyticssvc.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analytics: analytics}
}

// GetOwnerOverview returns aggregated analytics across the authenticated creator's links and profile.
func (h *AnalyticsHandler) GetOwnerOverview(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	q, err := parseAnalyticsQuery(c)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	report, err := h.analytics.GetOwnerOverview(c.UserContext(), principal.UserID, q)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	return utils.OK(c, report)
}

// GetProfileAnalytics returns analytics for the authenticated creator's profile page.
func (h *AnalyticsHandler) GetProfileAnalytics(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	q, err := parseAnalyticsQuery(c)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	report, err := h.analytics.GetProfileAnalytics(c.UserContext(), principal.UserID, q)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	return utils.OK(c, report)
}

// GetLinkAnalytics returns detailed analytics for a single bio_link or short_link owned by the creator.
func (h *AnalyticsHandler) GetLinkAnalytics(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	targetType := c.Params("targetType")
	targetID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid target id")
	}

	q, err := parseAnalyticsQuery(c)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	report, err := h.analytics.GetLinkAnalytics(c.UserContext(), principal.UserID, targetType, targetID, q)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	return utils.OK(c, report)
}

// GetAdminOverview returns platform-wide analytics for administrators.
func (h *AnalyticsHandler) GetAdminOverview(c *fiber.Ctx) error {
	q, err := parseAnalyticsQuery(c)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	report, err := h.analytics.GetAppOverview(c.UserContext(), q)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	return utils.OK(c, report)
}

// GetAdminTopLinks returns the highest-clicked links across the platform for administrators.
func (h *AnalyticsHandler) GetAdminTopLinks(c *fiber.Ctx) error {
	q, err := parseAnalyticsQuery(c)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	report, err := h.analytics.GetTopLinksGlobal(c.UserContext(), q)
	if err != nil {
		return mapAnalyticsError(c, err)
	}
	return utils.OK(c, report)
}

func parseAnalyticsQuery(c *fiber.Ctx) (analyticssvc.QueryParams, error) {
	includeBots := false
	if raw := c.Query("include_bots"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return analyticssvc.QueryParams{}, fmt.Errorf("%w: 'include_bots' must be a boolean", shared.ErrInvalidInput)
		}
		includeBots = parsed
	}
	limit := 0
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			return analyticssvc.QueryParams{}, fmt.Errorf("%w: 'limit' must be a positive integer", shared.ErrInvalidInput)
		}
		limit = parsed
	}
	return analyticssvc.QueryParams{
		From:        c.Query("from"),
		To:          c.Query("to"),
		IncludeBots: includeBots,
		Limit:       limit,
	}, nil
}

func mapAnalyticsError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, shared.ErrInvalidInput):
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, shared.ErrProfileNotFound),
		errors.Is(err, shared.ErrBioLinkNotFound),
		errors.Is(err, shared.ErrShortLinkNotFound):
		return utils.FailMessage(c, fiber.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, shared.ErrPlanFeatureRequired),
		errors.Is(err, shared.ErrPlanLimitReached):
		return utils.FailMessage(c, fiber.StatusForbidden, "PLAN_UPGRADE_REQUIRED", err.Error())
	default:
		return utils.FailMessage(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "analytics query failed")
	}
}
