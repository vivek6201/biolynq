package billing

import (
	"errors"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
)

const currencyINR = "INR"

// ErrPaymentsDisabled is returned when no payment provider is configured.
var ErrPaymentsDisabled = errors.New("payments are currently unavailable")

// ErrProviderNotFound is returned when a webhook arrives for an unknown provider.
var ErrProviderNotFound = errors.New("payment provider not configured")

// CheckoutInput is the user-supplied request to buy a paid plan.
// Price is NEVER accepted from the client; it is computed strictly from the plans table.
type CheckoutInput struct {
	PlanSlug       string `json:"plan_slug" validate:"required,min=2,max=64"`
	DurationMonths int    `json:"duration_months" validate:"required,oneof=1 6 12"`
	CouponCode     string `json:"coupon_code" validate:"omitempty,max=40"`
}

// CheckoutResult returns the created payment record and provider-specific checkout payload.
type CheckoutResult struct {
	OrderID         uuid.UUID      `json:"order_id"`
	Provider        string         `json:"provider"`
	ProviderOrderID string         `json:"provider_order_id"`
	PlanSlug        string         `json:"plan_slug"`
	DurationMonths  int            `json:"duration_months"`
	AmountPaise     int            `json:"amount_paise"`
	DiscountPaise   int            `json:"discount_paise"`
	CouponCode      string         `json:"coupon_code,omitempty"`
	Currency        string         `json:"currency"`
	Status          string         `json:"status"`
	ClientPayload   map[string]any `json:"client_payload"`
}

// PaymentSummary is a safe view of a creator's payment record.
type PaymentSummary struct {
	ID                uuid.UUID            `json:"id"`
	PlanSlug          string               `json:"plan_slug"`
	DurationMonths    int                  `json:"duration_months"`
	AmountPaise       int                  `json:"amount_paise"`
	DiscountPaise     int                  `json:"discount_paise"`
	CouponCode        *string              `json:"coupon_code,omitempty"`
	Currency          string               `json:"currency"`
	Status            models.PaymentStatus `json:"status"`
	Provider          string               `json:"provider"`
	ProviderOrderID   *string              `json:"provider_order_id,omitempty"`
	ProviderPaymentID *string              `json:"provider_payment_id,omitempty"`
	InvoiceNumber     *string              `json:"invoice_number,omitempty"`
	FailureReason     string               `json:"failure_reason,omitempty"`
	PaidAt            *string              `json:"paid_at,omitempty"`
	PlanExpiresAt     *string              `json:"plan_expires_at,omitempty"`
	CreatedAt         string               `json:"created_at"`
}
