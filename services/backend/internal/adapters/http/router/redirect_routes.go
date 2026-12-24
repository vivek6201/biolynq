package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
)

// RegisterRedirectRoutes mounts public short-link (/s/:code) and bio-link (/l/:linkId) redirects.
func RegisterRedirectRoutes(
	app fiber.Router,
	h *handler.RedirectHandler,
	redirectLimiter fiber.Handler,
) {
	if h == nil {
		return
	}

	app.Get("/s/:code", redirectLimiter, h.RedirectShort)
	app.Get("/l/:linkId", redirectLimiter, h.RedirectBioLink)
}
