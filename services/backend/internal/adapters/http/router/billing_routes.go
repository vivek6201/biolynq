package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/models"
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
	billing.Post("/coupons/validate", checkoutLimiter, h.ValidateCoupon)
	billing.Post("/vouchers/redeem", checkoutLimiter, h.RedeemVoucher)
	billing.Get("/vouchers", h.ListMyVouchers)
	billing.Get("/vouchers/:id/receipt", h.GetVoucherReceipt)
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

		// RBAC-moderated coupons & vouchers endpoints:
		// - viewer+: list coupons & redemptions
		// - moderator+: instant pause / resume kill switch
		// - admin / super_admin: create & edit coupons/vouchers
		adminCoupons := v1.Group("/admin/coupons", middleware.RequireAdmin(adminSvc))
		adminCoupons.Get("/", h.AdminListCoupons)
		adminCoupons.Get("/:id/redemptions", h.AdminListCouponRedemptions)
		adminCoupons.Patch("/:id/status", middleware.RequireAdmin(adminSvc, models.AdminRoleModerator, models.AdminRoleAdmin, models.AdminRoleSuperAdmin), h.AdminSetCouponStatus)
		adminCoupons.Post("/", middleware.RequireAdmin(adminSvc, models.AdminRoleAdmin, models.AdminRoleSuperAdmin), h.AdminCreateCoupon)
		adminCoupons.Patch("/:id", middleware.RequireAdmin(adminSvc, models.AdminRoleAdmin, models.AdminRoleSuperAdmin), h.AdminUpdateCoupon)
	}
}
