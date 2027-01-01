package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/models"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

// RegisterPlanRoutes mounts public pricing and admin plan/feature management routes under /v1.
func RegisterPlanRoutes(
	v1 fiber.Router,
	h *handler.PlanHandler,
	adminSvc *authsvc.AdminAuthService,
) {
	if h == nil {
		return
	}

	v1.Get("/public/plans", h.ListPublicPlans)

	if adminSvc == nil {
		return
	}

	admin := v1.Group("/admin", middleware.RequireAdmin(adminSvc))
	admin.Get("/features", h.ListFeatures)
	admin.Get("/plans", h.ListAllPlans)

	manage := v1.Group("/admin", middleware.RequireAdmin(adminSvc, models.AdminRoleAdmin, models.AdminRoleSuperAdmin))
	manage.Post("/features", h.CreateFeature)
	manage.Patch("/features/:key", h.UpdateFeature)
	manage.Post("/plans", h.CreatePlan)
	manage.Patch("/plans/:id", h.UpdatePlan)
	manage.Delete("/plans/:id", h.DeletePlan)
	manage.Patch("/users/:id/plan", h.AssignUserPlan)
}
