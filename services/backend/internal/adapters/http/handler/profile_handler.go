package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	profilesvc "github.com/vivek6201/biolynq/internal/services/profile"
	redirectsvc "github.com/vivek6201/biolynq/internal/services/redirect"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// ProfileHandler serves creator profile and public bio page HTTP endpoints.
type ProfileHandler struct {
	profiles  *profilesvc.ProfileService
	redirects *redirectsvc.RedirectService
}

// NewProfileHandler constructs a ProfileHandler.
func NewProfileHandler(profiles *profilesvc.ProfileService) *ProfileHandler {
	return &ProfileHandler{profiles: profiles}
}

// WithTracker attaches a RedirectService so public profile views emit profile_view telemetry.
func (h *ProfileHandler) WithTracker(r *redirectsvc.RedirectService) *ProfileHandler {
	h.redirects = r
	return h
}

// GetMe returns the authenticated creator's profile.
func (h *ProfileHandler) GetMe(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	profile, err := h.profiles.GetMyProfile(c.UserContext(), principal.UserID)
	if err != nil {
		return mapProfileError(c, err)
	}
	return utils.OK(c, profile)
}

// UpdateMe applies partial updates to the authenticated creator's profile.
func (h *ProfileHandler) UpdateMe(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	req, ok := utils.ParseAndValidate[profilesvc.UpdateProfileInput](c)
	if !ok {
		return nil
	}

	profile, err := h.profiles.UpdateMyProfile(c.UserContext(), principal.UserID, *req)
	if err != nil {
		return mapProfileError(c, err)
	}
	return utils.OK(c, profile)
}

// ListPublicUsernames returns published usernames and updated timestamps for sitemap generation.
func (h *ProfileHandler) ListPublicUsernames(c *fiber.Ctx) error {
	entries, err := h.profiles.ListPublishedUsernames(c.UserContext(), 5000)
	if err != nil {
		return mapProfileError(c, err)
	}
	return utils.OK(c, entries)
}

// CheckUsername checks whether a profile username is valid and available in the DB.
func (h *ProfileHandler) CheckUsername(c *fiber.Ctx) error {
	username := c.Query("username")
	avail, err := h.profiles.CheckUsernameAvailable(c.UserContext(), username)
	if err != nil {
		return mapProfileError(c, err)
	}
	return utils.OK(c, avail)
}

// GetPublic returns a published creator bio page by username.
func (h *ProfileHandler) GetPublic(c *fiber.Ctx) error {
	username := c.Params("username")
	profile, err := h.profiles.GetPublicProfile(c.UserContext(), username)
	if err != nil {
		return mapProfileError(c, err)
	}
	if h.redirects != nil && profile.OwnerUserID != uuid.Nil {
		h.redirects.TrackProfileView(c.UserContext(), profile.ID, profile.OwnerUserID, extractClickMeta(c))
	}
	return utils.OK(c, profile)
}

func mapProfileError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, shared.ErrProfileNotFound):
		return utils.FailMessage(c, fiber.StatusNotFound, "PROFILE_NOT_FOUND", err.Error())
	case errors.Is(err, shared.ErrInvalidInput):
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, shared.ErrUsernameNotAvailable):
		return utils.FailMessage(c, fiber.StatusConflict, "USERNAME_NOT_AVAILABLE", err.Error())
	case errors.Is(err, shared.ErrPlanFeatureRequired),
		errors.Is(err, shared.ErrPlanLimitReached):
		return utils.FailMessage(c, fiber.StatusForbidden, "PLAN_UPGRADE_REQUIRED", err.Error())
	default:
		return utils.FailMessage(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "profile operation failed")
	}
}
