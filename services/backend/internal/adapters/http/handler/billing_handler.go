package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	paymentadapter "github.com/vivek6201/biolynq/internal/adapters/payment"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	paymentrepo "github.com/vivek6201/biolynq/internal/repository/payment"
	billingsvc "github.com/vivek6201/biolynq/internal/services/billing"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// BillingHandler exposes creator checkout, order status polling, payment history,
// and signature-verified provider webhook endpoints.
type BillingHandler struct {
	svc      *billingsvc.Service
	auditPub stream.AuditPublisher
}

// NewBillingHandler constructs a BillingHandler.
func NewBillingHandler(svc *billingsvc.Service) *BillingHandler {
	return &BillingHandler{svc: svc}
}

// CreateCheckout creates a pending payment row and initializes an order with the active provider.
func (h *BillingHandler) CreateCheckout(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	var in billingsvc.CheckoutInput
	if err := c.BodyParser(&in); err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_JSON", "invalid request body")
	}

	res, err := h.svc.CreateCheckout(c.UserContext(), principal.UserID, principal.Email, principal.Username, in)
	if err != nil {
		switch {
		case errors.Is(err, billingsvc.ErrPaymentsDisabled):
			return utils.FailMessage(c, fiber.StatusServiceUnavailable, "PAYMENTS_DISABLED", "payments are not configured yet")
		case errors.Is(err, shared.ErrInvalidInput):
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", err.Error())
		case errors.Is(err, shared.ErrNotFound):
			return utils.FailMessage(c, fiber.StatusNotFound, "PLAN_NOT_FOUND", "plan not found")
		default:
			slog.Error("failed to create checkout", "user_id", principal.UserID, "plan_slug", in.PlanSlug, "error", err)
			return utils.FailMessage(c, fiber.StatusInternalServerError, "CHECKOUT_FAILED", "failed to start checkout")
		}
	}
	return utils.Created(c, res)
}

// GetOrder returns the creator's order status, pulling from the provider if still pending.
func (h *BillingHandler) GetOrder(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	orderID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_ORDER_ID", "invalid order id")
	}

	summary, err := h.svc.GetOrder(c.UserContext(), principal.UserID, orderID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return utils.FailMessage(c, fiber.StatusNotFound, "ORDER_NOT_FOUND", "order not found")
		}
		slog.Error("failed to fetch order", "user_id", principal.UserID, "order_id", orderID, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "ORDER_LOAD_FAILED", "failed to load order")
	}
	return utils.OK(c, summary)
}

// ListPayments returns the creator's recent payment history.
func (h *BillingHandler) ListPayments(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	limit, _ := strconv.Atoi(c.Query("limit", "25"))
	items, err := h.svc.ListPayments(c.UserContext(), principal.UserID, limit)
	if err != nil {
		slog.Error("failed to list payments", "user_id", principal.UserID, "error", err)
		return utils.FailMessage(c, fiber.StatusInternalServerError, "PAYMENTS_LOAD_FAILED", "failed to load payment history")
	}
	return utils.OK(c, fiber.Map{"items": items})
}

// GetInvoice serves a printable/downloadable HTML invoice for a paid order owned by the user.
func (h *BillingHandler) GetInvoice(c *fiber.Ctx) error {
	principal, ok := middleware.UserFromCtx(c)
	if !ok {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	paymentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_PAYMENT_ID", "invalid payment id")
	}

	invNum, htmlBody, err := h.svc.GetInvoiceHTML(c.UserContext(), principal.UserID, paymentID, principal.Email)
	if err != nil {
		switch {
		case errors.Is(err, shared.ErrNotFound):
			return utils.FailMessage(c, fiber.StatusNotFound, "PAYMENT_NOT_FOUND", "payment not found")
		case errors.Is(err, billingsvc.ErrInvoiceNotReady):
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVOICE_NOT_READY", err.Error())
		default:
			slog.Error("failed to render invoice", "user_id", principal.UserID, "payment_id", paymentID, "error", err)
			return utils.FailMessage(c, fiber.StatusInternalServerError, "INVOICE_ERROR", "failed to generate invoice")
		}
	}

	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	c.Set(fiber.HeaderContentDisposition, `inline; filename="invoice-`+invNum+`.html"`)
	c.Set(fiber.HeaderCacheControl, "private, no-store")
	return c.SendString(htmlBody)
}

// Webhook receives raw payment provider webhook payloads and verifies signatures before upgrading users.
func (h *BillingHandler) Webhook(c *fiber.Ctx) error {
	provider := c.Params("provider")
	rawBody := append([]byte(nil), c.Body()...)

	headers := make(http.Header)
	c.Request().Header.VisitAll(func(key, val []byte) {
		headers.Add(string(key), string(val))
	})

	err := h.svc.HandleWebhook(c.UserContext(), provider, rawBody, headers)
	if err != nil {
		switch {
		case errors.Is(err, billingsvc.ErrProviderNotFound):
			return utils.FailMessage(c, fiber.StatusNotFound, "PAYMENT_PROVIDER_NOT_FOUND", "unknown payment provider")
		case errors.Is(err, paymentadapter.ErrInvalidSignature):
			slog.Warn("rejected payment webhook with invalid signature", "provider", provider)
			return utils.FailMessage(c, fiber.StatusUnauthorized, "INVALID_SIGNATURE", "invalid webhook signature")
		case errors.Is(err, paymentrepo.ErrAmountMismatch):
			slog.Error("rejected payment webhook with amount/currency mismatch", "provider", provider, "error", err)
			return utils.FailMessage(c, fiber.StatusBadRequest, "AMOUNT_MISMATCH", "payment amount mismatch")
		case errors.Is(err, shared.ErrInvalidInput):
			return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_WEBHOOK", err.Error())
		default:
			slog.Error("failed to process payment webhook", "provider", provider, "error", err)
			return utils.FailMessage(c, fiber.StatusInternalServerError, "WEBHOOK_ERROR", "failed to process webhook")
		}
	}
	return utils.OK(c, fiber.Map{"received": true})
}
