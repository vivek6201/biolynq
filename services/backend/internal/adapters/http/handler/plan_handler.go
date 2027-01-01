package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	plansvc "github.com/vivek6201/biolynq/internal/services/plan"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// PlanHandler serves public pricing plans and admin plan/feature management endpoints.
type PlanHandler struct {
	plans    *plansvc.Service
	auditPub stream.AuditPublisher
}

// NewPlanHandler constructs a PlanHandler.
func NewPlanHandler(plans *plansvc.Service) *PlanHandler {
	return &PlanHandler{plans: plans}
}

// WithAuditPublisher enables async Redis Stream audit logging for admin plan mutations.
func (h *PlanHandler) WithAuditPublisher(pub stream.AuditPublisher) *PlanHandler {
	h.auditPub = pub
	return h
}

// ListPublicPlans returns active public plans for the /pricing page.
func (h *PlanHandler) ListPublicPlans(c *fiber.Ctx) error {
	plans, err := h.plans.ListPublicPlans(c.UserContext())
	if err != nil {
		slog.Error("failed to load public plans", "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "PLANS_LOAD_FAILED", "failed to load plans")
	}
	return utils.OK(c, plans)
}

// ListFeatures returns the full feature catalog for the admin dropdown.
func (h *PlanHandler) ListFeatures(c *fiber.Ctx) error {
	features, err := h.plans.ListFeatures(c.UserContext())
	if err != nil {
		slog.Error("failed to load features catalog", "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "FEATURES_LOAD_FAILED", "failed to load features")
	}
	return utils.OK(c, features)
}

// CreateFeature registers a new feature in the platform catalog.
func (h *PlanHandler) CreateFeature(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[plansvc.CreateFeatureInput](c)
	if !ok {
		return nil
	}
	f, err := h.plans.CreateFeature(c.UserContext(), *req)
	if err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		}
		slog.Error("failed to create feature", "key", req.Key, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "FEATURE_CREATE_FAILED", "failed to create feature")
	}
	h.recordAudit(c, "feature.created", "feature", f.Key, map[string]any{
		"name":         f.Name,
		"value_type":   f.ValueType,
		"category":     f.Category,
		"is_available": f.IsAvailable,
	})
	return utils.Created(c, f)
}

// UpdateFeature edits an existing feature in the platform catalog.
func (h *PlanHandler) UpdateFeature(c *fiber.Ctx) error {
	key := c.Params("key")
	req, ok := utils.ParseAndValidate[plansvc.UpdateFeatureInput](c)
	if !ok {
		return nil
	}
	f, err := h.plans.UpdateFeature(c.UserContext(), key, *req)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "NOT_FOUND", "feature not found")
		}
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		}
		slog.Error("failed to update feature", "key", key, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "FEATURE_UPDATE_FAILED", "failed to update feature")
	}
	h.recordAudit(c, "feature.updated", "feature", f.Key, map[string]any{
		"name":         f.Name,
		"value_type":   f.ValueType,
		"category":     f.Category,
		"is_available": f.IsAvailable,
	})
	return utils.OK(c, f)
}

// ListAllPlans returns all plans (including private enterprise and inactive) for the admin console.
func (h *PlanHandler) ListAllPlans(c *fiber.Ctx) error {
	plans, err := h.plans.ListAllPlans(c.UserContext())
	if err != nil {
		slog.Error("failed to load admin plans", "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "PLANS_LOAD_FAILED", "failed to load plans")
	}
	return utils.OK(c, plans)
}

// CreatePlan creates a new public or custom enterprise plan.
func (h *PlanHandler) CreatePlan(c *fiber.Ctx) error {
	req, ok := utils.ParseAndValidate[plansvc.CreatePlanInput](c)
	if !ok {
		return nil
	}
	p, err := h.plans.CreatePlan(c.UserContext(), *req)
	if err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		}
		slog.Error("failed to create plan", "slug", req.Slug, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "PLAN_CREATE_FAILED", "failed to create plan")
	}
	h.recordAudit(c, "plan.created", "plan", p.ID.String(), map[string]any{
		"slug":              p.Slug,
		"name":              p.Name,
		"is_public":         p.IsPublic,
		"price_monthly_inr": p.PriceMonthlyINR,
		"price_annual_inr":  p.PriceAnnualINR,
	})
	return utils.Created(c, p)
}

// UpdatePlan edits a plan's metadata, pricing, and/or attached features.
func (h *PlanHandler) UpdatePlan(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid plan id")
	}
	req, ok := utils.ParseAndValidate[plansvc.UpdatePlanInput](c)
	if !ok {
		return nil
	}
	p, err := h.plans.UpdatePlan(c.UserContext(), id, *req)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "NOT_FOUND", "plan not found")
		}
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		}
		slog.Error("failed to update plan", "plan_id", id, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "PLAN_UPDATE_FAILED", "failed to update plan")
	}
	h.recordAudit(c, "plan.updated", "plan", p.ID.String(), map[string]any{
		"slug":              p.Slug,
		"name":              p.Name,
		"is_public":         p.IsPublic,
		"is_active":         p.IsActive,
		"price_monthly_inr": p.PriceMonthlyINR,
		"price_annual_inr":  p.PriceAnnualINR,
	})
	return utils.OK(c, p)
}

// DeletePlan soft-deletes a non-default plan with zero assigned users.
func (h *PlanHandler) DeletePlan(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid plan id")
	}
	if err := h.plans.DeletePlan(c.UserContext(), id); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "NOT_FOUND", "plan not found")
		}
		if errors.Is(err, plansvc.ErrPlanInUse) {
			return utils.FailMessage(c, fiber.StatusConflict, "PLAN_IN_USE", err.Error())
		}
		slog.Error("failed to delete plan", "plan_id", id, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "PLAN_DELETE_FAILED", "failed to delete plan")
	}
	h.recordAudit(c, "plan.deleted", "plan", id.String(), map[string]any{})
	return utils.OK(c, fiber.Map{"deleted": true})
}

// AssignUserPlan assigns any active plan (including private enterprise plans) to a user.
func (h *PlanHandler) AssignUserPlan(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}
	req, ok := utils.ParseAndValidate[plansvc.AssignUserPlanInput](c)
	if !ok {
		return nil
	}
	p, err := h.plans.AssignUserPlan(c.UserContext(), userID, *req)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "NOT_FOUND", "user or plan not found")
		}
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		}
		slog.Error("failed to assign user plan", "user_id", userID, "plan_slug", req.PlanSlug, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ASSIGN_PLAN_FAILED", "failed to assign plan")
	}
	h.recordAudit(c, "user.plan_assigned", "user", userID.String(), map[string]any{
		"plan_slug":  p.Slug,
		"expires_at": req.ExpiresAt,
	})
	return utils.OK(c, fiber.Map{
		"user_id": userID,
		"plan":    p.Slug,
		"expires_at": req.ExpiresAt,
	})
}

func (h *PlanHandler) recordAudit(c *fiber.Ctx, action, targetType, targetID string, meta map[string]any) {
	if h.auditPub == nil {
		return
	}
	actor, ok := middleware.AdminFromCtx(c)
	if !ok {
		return
	}
	raw, _ := json.Marshal(meta)
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	if err := h.auditPub.PublishAuditJob(c.UserContext(), stream.AuditJob{
		AdminID:    actor.AdminID,
		AdminEmail: actor.Email,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Metadata:   raw,
		IPAddress:  c.IP(),
		CreatedAt:  time.Now().UTC(),
	}); err != nil {
		slog.Error("failed to enqueue async plan audit log", "action", action, "target_id", targetID, "error", err)
	}
}
