package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

// RegisterUploadRoutes mounts authenticated presigned upload endpoints under /v1/uploads.
func RegisterUploadRoutes(v1 fiber.Router, h *handler.UploadHandler, authSvc *authsvc.AuthService) {
	if h == nil {
		return
	}
	uploads := v1.Group("/uploads", middleware.RequireUser(authSvc))
	uploads.Post("/presign", h.Presign)
}
