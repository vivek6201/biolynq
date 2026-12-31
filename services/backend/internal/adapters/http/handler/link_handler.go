package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	linksvc "github.com/vivek6201/biolynq/internal/services/link"
	shortenersvc "github.com/vivek6201/biolynq/internal/services/shortener"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// LinkHandler serves creator bio link and short-link management HTTP endpoints.
type LinkHandler struct {
	links     *linksvc.LinkService
	shortener *shortenersvc.ShortenerService
}

// NewLinkHandler constructs a LinkHandler.
func NewLinkHandler(links *linksvc.LinkService, shortener *shortenersvc.ShortenerService) *LinkHandler {
	return &LinkHandler{links: links, shortener: shortener}
}

type reorderLinksRequest struct {
	LinkIDs []uuid.UUID `json:"link_ids" validate:"required,min=1,dive,required"`
}

// ListLinks returns all bio links on the authenticated user's profile.
func (h *LinkHandler) ListLinks(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	links, err := h.links.ListBioLinks(c.UserContext(), principal.UserID)
	if err != nil {
		return mapLinkError(c, err)
	}
	return utils.OK(c, links)
}

// CreateLink creates a bio link and optionally converts it into a short link.
func (h *LinkHandler) CreateLink(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	req, ok := utils.ParseAndValidate[linksvc.CreateBioLinkInput](c)
	if !ok {
		return nil
	}

	link, err := h.links.CreateBioLink(c.UserContext(), principal.UserID, *req)
	if err != nil {
		return mapLinkError(c, err)
	}
	return utils.Created(c, link)
}

// UpdateLink updates an existing bio link owned by the user.
func (h *LinkHandler) UpdateLink(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	linkID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid link id")
	}

	req, ok := utils.ParseAndValidate[linksvc.UpdateBioLinkInput](c)
	if !ok {
		return nil
	}

	link, err := h.links.UpdateBioLink(c.UserContext(), principal.UserID, linkID, *req)
	if err != nil {
		return mapLinkError(c, err)
	}
	return utils.OK(c, link)
}

// DeleteLink deletes a bio link owned by the user.
func (h *LinkHandler) DeleteLink(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	linkID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid link id")
	}

	if err := h.links.DeleteBioLink(c.UserContext(), principal.UserID, linkID); err != nil {
		return mapLinkError(c, err)
	}
	return utils.OK(c, fiber.Map{"deleted": true})
}

// ReorderLinks updates the display order of the user's bio links.
func (h *LinkHandler) ReorderLinks(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	req, ok := utils.ParseAndValidate[reorderLinksRequest](c)
	if !ok {
		return nil
	}

	if err := h.links.ReorderBioLinks(c.UserContext(), principal.UserID, req.LinkIDs); err != nil {
		return mapLinkError(c, err)
	}
	return utils.OK(c, fiber.Map{"reordered": true})
}

// ListShortLinks lists all short links owned by the authenticated user.
func (h *LinkHandler) ListShortLinks(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	links, err := h.shortener.ListShortLinks(c.UserContext(), principal.UserID)
	if err != nil {
		return mapLinkError(c, err)
	}
	return utils.OK(c, links)
}

// CreateShortLink creates a standalone shortened URL.
func (h *LinkHandler) CreateShortLink(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	req, ok := utils.ParseAndValidate[shortenersvc.CreateShortLinkInput](c)
	if !ok {
		return nil
	}

	sl, err := h.shortener.CreateShortLink(c.UserContext(), principal.UserID, *req)
	if err != nil {
		return mapLinkError(c, err)
	}
	return utils.Created(c, sl)
}

// UpdateShortLink updates a standalone or attached short link.
func (h *LinkHandler) UpdateShortLink(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	linkID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid short link id")
	}

	req, ok := utils.ParseAndValidate[shortenersvc.UpdateShortLinkInput](c)
	if !ok {
		return nil
	}

	sl, err := h.shortener.UpdateShortLink(c.UserContext(), principal.UserID, linkID, *req)
	if err != nil {
		return mapLinkError(c, err)
	}
	return utils.OK(c, sl)
}

// DeleteShortLink deletes a short link owned by the user.
func (h *LinkHandler) DeleteShortLink(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	linkID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ID", "invalid short link id")
	}

	if err := h.shortener.DeleteShortLink(c.UserContext(), principal.UserID, linkID); err != nil {
		return mapLinkError(c, err)
	}
	return utils.OK(c, fiber.Map{"deleted": true})
}

// CheckAlias checks whether a custom short-link alias is valid and available.
func (h *LinkHandler) CheckAlias(c *fiber.Ctx) error {
	code := c.Query("code")
	avail, err := h.shortener.CheckAliasAvailable(c.UserContext(), code)
	if err != nil {
		return mapLinkError(c, err)
	}
	return utils.OK(c, avail)
}

func mapLinkError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, shared.ErrProfileNotFound),
		errors.Is(err, shared.ErrBioLinkNotFound),
		errors.Is(err, shared.ErrShortLinkNotFound):
		return utils.FailMessage(c, fiber.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, shared.ErrInvalidInput):
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, shared.ErrAliasNotAvailable):
		return utils.FailMessage(c, fiber.StatusConflict, "ALIAS_NOT_AVAILABLE", err.Error())
	case errors.Is(err, shared.ErrPlanFeatureRequired),
		errors.Is(err, shared.ErrPlanLimitReached):
		return utils.FailMessage(c, fiber.StatusForbidden, "PLAN_UPGRADE_REQUIRED", err.Error())
	default:
		return utils.FailMessage(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "link operation failed")
	}
}
