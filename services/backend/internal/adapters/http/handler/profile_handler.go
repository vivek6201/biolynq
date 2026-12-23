package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/services"
	"github.com/vivek6201/biolynq/internal/utils"
)

// ProfileHandler serves creator profile and public bio page HTTP endpoints.
type ProfileHandler struct {
	profiles *services.ProfileService
}

// NewProfileHandler constructs a ProfileHandler.
func NewProfileHandler(profiles *services.ProfileService) *ProfileHandler {
	return &ProfileHandler{profiles: profiles}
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

	req, ok := utils.ParseAndValidate[services.UpdateProfileInput](c)
	if !ok {
		return nil
	}

	profile, err := h.profiles.UpdateMyProfile(c.UserContext(), principal.UserID, *req)
	if err != nil {
		return mapProfileError(c, err)
	}
	return utils.OK(c, profile)
}

// GetPublic returns a published creator bio page by username.
func (h *ProfileHandler) GetPublic(c *fiber.Ctx) error {
	username := c.Params("username")
	profile, err := h.profiles.GetPublicProfile(c.UserContext(), username)
	if err != nil {
		return mapProfileError(c, err)
	}
	return utils.OK(c, profile)
}

func mapProfileError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, services.ErrProfileNotFound):
		return utils.FailMessage(c, fiber.StatusNotFound, "PROFILE_NOT_FOUND", err.Error())
	case errors.Is(err, services.ErrInvalidInput):
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, services.ErrUsernameNotAvailable):
		return utils.FailMessage(c, fiber.StatusConflict, "USERNAME_NOT_AVAILABLE", err.Error())
	default:
		return utils.FailMessage(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "profile operation failed")
	}
}
