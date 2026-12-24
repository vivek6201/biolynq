package handler

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	redirectsvc "github.com/vivek6201/biolynq/internal/services/redirect"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// RedirectHandler serves public high-throughput redirects (/s/:code and /l/:linkId).
type RedirectHandler struct {
	redirects *redirectsvc.RedirectService
}

// NewRedirectHandler constructs a RedirectHandler.
func NewRedirectHandler(redirects *redirectsvc.RedirectService) *RedirectHandler {
	return &RedirectHandler{redirects: redirects}
}

// RedirectShort resolves a short-link code, emits click telemetry, and returns 302 Found.
func (h *RedirectHandler) RedirectShort(c *fiber.Ctx) error {
	code := c.Params("code")
	target, err := h.redirects.ResolveShortLink(c.UserContext(), code)
	if err != nil {
		return mapRedirectError(c, err)
	}

	h.redirects.TrackClick(c.UserContext(), target, extractClickMeta(c))
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Redirect(target.URL, fiber.StatusFound)
}

// RedirectBioLink resolves a bio-link ID, emits click telemetry, and returns 302 Found.
func (h *RedirectHandler) RedirectBioLink(c *fiber.Ctx) error {
	linkID, err := uuid.Parse(c.Params("linkId"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusNotFound, "LINK_NOT_FOUND", "redirect target not found")
	}

	target, err := h.redirects.ResolveBioLink(c.UserContext(), linkID)
	if err != nil {
		return mapRedirectError(c, err)
	}

	h.redirects.TrackClick(c.UserContext(), target, extractClickMeta(c))
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Redirect(target.URL, fiber.StatusFound)
}

func extractClickMeta(c *fiber.Ctx) redirectsvc.ClickRequestMeta {
	// Clone strings so fasthttp buffer reuse cannot mutate queued async telemetry events.
	return redirectsvc.ClickRequestMeta{
		RawIP:       strings.Clone(c.IP()),
		UserAgent:   strings.Clone(c.Get(fiber.HeaderUserAgent)),
		Referer:     strings.Clone(c.Get(fiber.HeaderReferer)),
		UTMSource:   strings.Clone(c.Query("utm_source")),
		UTMMedium:   strings.Clone(c.Query("utm_medium")),
		UTMCampaign: strings.Clone(c.Query("utm_campaign")),
	}
}

func mapRedirectError(c *fiber.Ctx, err error) error {
	if errors.Is(err, shared.ErrRedirectNotFound) {
		return utils.FailMessage(c, fiber.StatusNotFound, "LINK_NOT_FOUND", err.Error())
	}
	return utils.FailMessage(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "redirect failed")
}
