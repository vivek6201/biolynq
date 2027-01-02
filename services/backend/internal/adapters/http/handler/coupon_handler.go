package handler

import (
	"errors"
	"log/slog"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	couponrepo "github.com/vivek6201/biolynq/internal/repository/coupon"
	billingsvc "github.com/vivek6201/biolynq/internal/services/billing"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// ValidateCoupon previews a discount coupon against the selected plan & duration.
func (h *BillingHandler) ValidateCoupon(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	var in billingsvc.ValidateCouponInput
	if err := c.BodyParser(&in); err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_JSON", "invalid request body")
	}
	res, err := h.svc.ValidateCoupon(c.UserContext(), principal.UserID, in)
	if err != nil {
		switch {
		case errors.Is(err, shared.ErrNotFound):
			return utils.FailMessage(c, fiber.StatusNotFound, "PLAN_NOT_FOUND", "plan not found")
		case errors.Is(err, shared.ErrInvalidInput):
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_COUPON", err.Error())
		default:
			slog.Error("failed to validate coupon", "user_id", principal.UserID, "error", err)
			return utils.FailMessage(c, fiber.StatusInternalServerError, "COUPON_ERROR", "failed to validate promo code")
		}
	}
	return utils.OK(c, res)
}

// RedeemVoucher redeems a free-plan voucher directly without Razorpay.
func (h *BillingHandler) RedeemVoucher(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	var in billingsvc.RedeemVoucherInput
	if err := c.BodyParser(&in); err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_JSON", "invalid request body")
	}
	res, err := h.svc.RedeemVoucher(c.UserContext(), principal.UserID, in)
	if err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_VOUCHER", err.Error())
		}
		slog.Error("failed to redeem voucher", "user_id", principal.UserID, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "VOUCHER_ERROR", "failed to redeem voucher")
	}
	return utils.OK(c, res)
}

// ListMyVouchers returns the authenticated creator's redeemed voucher history.
func (h *BillingHandler) ListMyVouchers(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	limit, _ := strconv.Atoi(c.Query("limit", "25"))
	items, err := h.svc.ListMyVouchers(c.UserContext(), principal.UserID, limit)
	if err != nil {
		slog.Error("failed to list user vouchers", "user_id", principal.UserID, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "VOUCHERS_LOAD_FAILED", "failed to load voucher history")
	}
	return utils.OK(c, fiber.Map{"items": items})
}

// GetVoucherReceipt serves a printable ₹0 voucher grant receipt for a redeemed voucher.
func (h *BillingHandler) GetVoucherReceipt(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}
	redemptionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_VOUCHER_ID", "invalid voucher redemption id")
	}
	receiptNum, htmlBody, err := h.svc.GetVoucherReceiptHTML(c.UserContext(), principal.UserID, redemptionID, principal.Email)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "VOUCHER_NOT_FOUND", "voucher receipt not found")
		}
		slog.Error("failed to render voucher receipt", "user_id", principal.UserID, "redemption_id", redemptionID, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "RECEIPT_ERROR", "failed to generate voucher receipt")
	}
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	c.Set(fiber.HeaderContentDisposition, `inline; filename="receipt-`+receiptNum+`.html"`)
	c.Set(fiber.HeaderCacheControl, "private, no-store")
	return c.SendString(htmlBody)
}

// AdminListCoupons returns paginated coupons and vouchers (viewer, moderator, admin, super_admin).
func (h *BillingHandler) AdminListCoupons(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	res, err := h.svc.AdminListCoupons(c.UserContext(), couponrepo.ListFilter{
		Kind:     c.Query("kind", ""),
		Status:   c.Query("status", ""),
		Search:   c.Query("search", ""),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		slog.Error("failed to list admin coupons", "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ADMIN_COUPONS_ERROR", "failed to load coupons")
	}
	return utils.OK(c, res)
}

// AdminListCouponRedemptions returns redemption history for a single coupon/voucher.
func (h *BillingHandler) AdminListCouponRedemptions(c *fiber.Ctx) error {
	couponID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_COUPON_ID", "invalid coupon id")
	}
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	items, err := h.svc.AdminListCouponRedemptions(c.UserContext(), couponID, limit)
	if err != nil {
		slog.Error("failed to list coupon redemptions", "coupon_id", couponID, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "REDEMPTIONS_ERROR", "failed to load redemptions")
	}
	return utils.OK(c, fiber.Map{"items": items})
}

// AdminCreateCoupon creates a discount coupon or voucher (admin, super_admin only).
func (h *BillingHandler) AdminCreateCoupon(c *fiber.Ctx) error {
	var in billingsvc.CreateCouponInput
	if err := c.BodyParser(&in); err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_JSON", "invalid request body")
	}
	created, err := h.svc.AdminCreateCoupon(c.UserContext(), in)
	if err != nil {
		if errors.Is(err, shared.ErrInvalidInput) {
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		}
		slog.Error("failed to create coupon", "code", in.Code, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "COUPON_CREATE_FAILED", "failed to create coupon")
	}
	h.recordAudit(c, "coupon.created", "coupon", created.ID.String(), map[string]any{
		"code": created.Code,
		"kind": created.Kind,
	})
	return utils.Created(c, created)
}

// AdminUpdateCoupon edits an existing coupon or voucher (admin, super_admin only).
func (h *BillingHandler) AdminUpdateCoupon(c *fiber.Ctx) error {
	couponID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_COUPON_ID", "invalid coupon id")
	}
	var in billingsvc.UpdateCouponInput
	if err := c.BodyParser(&in); err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_JSON", "invalid request body")
	}
	updated, err := h.svc.AdminUpdateCoupon(c.UserContext(), couponID, in)
	if err != nil {
		switch {
		case errors.Is(err, shared.ErrNotFound):
			return utils.FailMessage(c, fiber.StatusNotFound, "COUPON_NOT_FOUND", "coupon not found")
		case errors.Is(err, shared.ErrInvalidInput):
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		default:
			slog.Error("failed to update coupon", "coupon_id", couponID, "error", err)
			return utils.FailMessage(c, fiber.StatusInternalServerError, "COUPON_UPDATE_FAILED", "failed to update coupon")
		}
	}
	h.recordAudit(c, "coupon.updated", "coupon", updated.ID.String(), map[string]any{
		"code":      updated.Code,
		"is_active": updated.IsActive,
	})
	return utils.OK(c, updated)
}

type setCouponStatusRequest struct {
	IsActive bool `json:"is_active"`
}

// AdminSetCouponStatus toggles the instant pause / kill switch (moderator, admin, super_admin).
func (h *BillingHandler) AdminSetCouponStatus(c *fiber.Ctx) error {
	couponID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_COUPON_ID", "invalid coupon id")
	}
	var req setCouponStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_JSON", "invalid request body")
	}
	updated, err := h.svc.AdminSetCouponActive(c.UserContext(), couponID, req.IsActive)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "COUPON_NOT_FOUND", "coupon not found")
		}
		slog.Error("failed to toggle coupon status", "coupon_id", couponID, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "COUPON_STATUS_FAILED", "failed to update coupon status")
	}
	action := "coupon.paused"
	if updated.IsActive {
		action = "coupon.resumed"
	}
	h.recordAudit(c, action, "coupon", updated.ID.String(), map[string]any{
		"code":      updated.Code,
		"is_active": updated.IsActive,
	})
	return utils.OK(c, updated)
}
