package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

// RegisterLinkRoutes mounts authenticated bio link and short-link management routes.
func RegisterLinkRoutes(
	v1 fiber.Router,
	h *handler.LinkHandler,
	authSvc *authsvc.AuthService,
) {
	if h == nil || authSvc == nil {
		return
	}

	requireUser := middleware.RequireUser(authSvc)

	links := v1.Group("/links", requireUser)
	links.Get("/", h.ListLinks)
	links.Post("/", h.CreateLink)
	links.Patch("/reorder", h.ReorderLinks)
	links.Patch("/:id", h.UpdateLink)
	links.Delete("/:id", h.DeleteLink)

	shortLinks := v1.Group("/s", requireUser)
	shortLinks.Get("/check-alias", h.CheckAlias)
	shortLinks.Get("/", h.ListShortLinks)
	shortLinks.Post("/", h.CreateShortLink)
	shortLinks.Patch("/:id", h.UpdateShortLink)
	shortLinks.Delete("/:id", h.DeleteShortLink)
}
