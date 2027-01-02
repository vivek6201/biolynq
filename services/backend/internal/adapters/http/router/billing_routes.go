package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

// RegisterBillingRoutes mounts creator checkout/history endpoints, admin payment moderation routes,
// and public webhook receivers.
func RegisterBillingRoutes(v1 fiber.Router, h *handler.BillingHandler, authSvc *authsvc.AuthService, adminSvc *authsvc.AdminAuthService, checkoutLimiter fiber.Handler) {
	if h == nil {
		return
	}

	// Public signature-verified webhook endpoint (no session auth cookie).
	v1.Post("/webhooks/payments/:provider", h.Webhook)

	// Authenticated creator billing endpoints.
	billing := v1.Group("/billing", middleware.RequireUser(authSvc))
	billing.Post("/checkout", checkoutLimiter, h.CreateCheckout)
	billing.Get("/orders/:id", h.GetOrder)
	billing.Get("/payments", h.ListPayments)
	billing.Get("/payments/:id/invoice", h.GetInvoice)

	// Isolated admin payment verification & moderation endpoints.
	if adminSvc != nil {
		adminPay := v1.Group("/admin/payments", middleware.RequireAdmin(adminSvc))
		adminPay.Get("/", h.AdminListPayments)
		adminPay.Post("/:id/reconcile", h.AdminReconcilePayment)
		adminPay.Post("/:id/mark-refunded", h.AdminMarkRefunded)
		adminPay.Get("/:id/invoice", h.AdminGetInvoice)
	}
}
