package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	paymentrepo "github.com/vivek6201/biolynq/internal/repository/payment"
	billingsvc "github.com/vivek6201/biolynq/internal/services/billing"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// WithAuditPublisher enables async audit logging for admin payment moderation actions.
func (h *BillingHandler) WithAuditPublisher(pub stream.AuditPublisher) *BillingHandler {
	h.auditPub = pub
	return h
}

// AdminListPayments returns paginated, filtered payments and revenue stats for the admin console.
func (h *BillingHandler) AdminListPayments(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	filter := paymentrepo.AdminPaymentFilter{
		Status:   c.Query("status", ""),
		Provider: c.Query("provider", ""),
		Search:   c.Query("search", ""),
		Page:     page,
		PageSize: pageSize,
	}

	res, err := h.svc.AdminListPayments(c.UserContext(), filter)
	if err != nil {
		slog.Error("failed to list admin payments", "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ADMIN_PAYMENTS_ERROR", "failed to load payments")
	}
	return utils.OK(c, res)
}

// AdminReconcilePayment forces an immediate status check against the payment provider.
func (h *BillingHandler) AdminReconcilePayment(c *fiber.Ctx) error {
	paymentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_PAYMENT_ID", "invalid payment id")
	}
	item, err := h.svc.AdminReconcilePayment(c.UserContext(), paymentID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "PAYMENT_NOT_FOUND", "payment not found")
		}
		slog.Error("failed to reconcile payment", "payment_id", paymentID, "error", err)
		return utils.FailMessage(c, fiber.StatusBadGateway, "RECONCILE_FAILED", "failed to reconcile payment with provider")
	}
	h.recordAudit(c, "payment.reconciled", "payment", paymentID.String(), map[string]any{
		"status":   item.Status,
		"provider": item.Provider,
		"plan":     item.PlanSlug,
	})
	return utils.OK(c, item)
}

type adminRefundRequest struct {
	Reason       string `json:"reason" validate:"required,min=3,max=300"`
	RevertToFree bool   `json:"revert_to_free"`
}

// AdminMarkRefunded marks a payment as refunded and optionally reverts the user to Free.
func (h *BillingHandler) AdminMarkRefunded(c *fiber.Ctx) error {
	paymentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_PAYMENT_ID", "invalid payment id")
	}
	req, ok := utils.ParseAndValidate[adminRefundRequest](c)
	if !ok {
		return nil
	}
	summary, err := h.svc.AdminMarkRefunded(c.UserContext(), paymentID, req.Reason, req.RevertToFree)
	if err != nil {
		switch {
		case errors.Is(err, shared.ErrNotFound):
			return utils.FailMessage(c, fiber.StatusNotFound, "PAYMENT_NOT_FOUND", "payment not found")
		case errors.Is(err, shared.ErrInvalidInput):
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		default:
			slog.Error("failed to mark payment refunded", "payment_id", paymentID, "error", err)
			return utils.FailMessage(c, fiber.StatusInternalServerError, "REFUND_UPDATE_FAILED", "failed to update payment")
		}
	}
	h.recordAudit(c, "payment.refunded", "payment", paymentID.String(), map[string]any{
		"reason":         req.Reason,
		"revert_to_free": req.RevertToFree,
		"plan":           summary.PlanSlug,
	})
	return utils.OK(c, summary)
}

// AdminGetInvoice serves a printable HTML invoice for any paid order.
func (h *BillingHandler) AdminGetInvoice(c *fiber.Ctx) error {
	paymentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_PAYMENT_ID", "invalid payment id")
	}
	invNum, htmlBody, err := h.svc.AdminGetInvoiceHTML(c.UserContext(), paymentID)
	if err != nil {
		switch {
		case errors.Is(err, shared.ErrNotFound):
			return utils.FailMessage(c, fiber.StatusNotFound, "PAYMENT_NOT_FOUND", "payment not found")
		case errors.Is(err, billingsvc.ErrInvoiceNotReady):
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVOICE_NOT_READY", err.Error())
		default:
			slog.Error("failed to render admin invoice", "payment_id", paymentID, "error", err)
			return utils.FailMessage(c, fiber.StatusInternalServerError, "INVOICE_ERROR", "failed to generate invoice")
		}
	}
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	c.Set(fiber.HeaderContentDisposition, `inline; filename="invoice-`+invNum+`.html"`)
	c.Set(fiber.HeaderCacheControl, "private, no-store")
	return c.SendString(htmlBody)
}

func (h *BillingHandler) recordAudit(c *fiber.Ctx, action, targetType, targetID string, meta map[string]any) {
	if h.auditPub == nil {
		return
	}
	actor, ok := middleware.AdminFromCtx(c)
	if !ok {
		return
	}
	raw, _ := json.Marshal(meta)
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	if err := h.auditPub.PublishAuditJob(c.UserContext(), stream.AuditJob{
		AdminID:    actor.AdminID,
		AdminEmail: actor.Email,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Metadata:   raw,
		IPAddress:  c.IP(),
		CreatedAt:  time.Now().UTC(),
	}); err != nil {
		slog.Error("failed to enqueue async payment audit log", "action", action, "target_id", targetID, "error", err)
	}
}
