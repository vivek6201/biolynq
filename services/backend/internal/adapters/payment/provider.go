package payment

import (
	"context"
	"errors"
	"net/http"
)

// EventType is the normalized payment lifecycle event returned by any provider adapter.
type EventType string

const (
	EventPending  EventType = "payment.pending"
	EventPaid     EventType = "payment.paid"
	EventFailed   EventType = "payment.failed"
	EventRefunded EventType = "payment.refunded"
	EventExpired  EventType = "payment.expired"
)

// ErrInvalidSignature is returned when a webhook signature fails verification.
var ErrInvalidSignature = errors.New("invalid payment webhook signature")

// ErrUnsupportedEvent is returned when a provider sends an event type we safely ignore.
var ErrUnsupportedEvent = errors.New("unsupported payment webhook event")

// CheckoutRequest is the provider-agnostic input for creating a one-time checkout order.
type CheckoutRequest struct {
	OrderID        string
	AmountPaise    int
	Currency       string
	PlanSlug       string
	DurationMonths int
	UserID         string
	UserEmail      string
	UserName       string
	UserPhone      string
	Description    string
	Notes          map[string]string
}

// CheckoutSession is returned by CreateCheckout and sent to the frontend to launch payment.
type CheckoutSession struct {
	Provider        string         `json:"provider"`
	ProviderOrderID string         `json:"provider_order_id"`
	AmountPaise     int            `json:"amount_paise"`
	Currency        string         `json:"currency"`
	ClientPayload   map[string]any `json:"client_payload"`
}

// WebhookEvent is the normalized settlement event parsed from a webhook or status lookup.
type WebhookEvent struct {
	EventID           string
	EventType         EventType
	Provider          string
	ProviderOrderID   string
	ProviderPaymentID string
	AmountPaise       int
	Currency          string
	FailureReason     string
	RawPayload        []byte
}

// Provider defines the swappable adapter contract for any payment gateway
// (Razorpay, Cashfree, PhonePe, Stripe, etc.).
type Provider interface {
	// Name returns the lowercase provider identifier (e.g. "razorpay", "cashfree", "mock").
	Name() string
	// CreateCheckout creates a one-time order/session with the payment provider.
	CreateCheckout(ctx context.Context, req CheckoutRequest) (*CheckoutSession, error)
	// ParseAndVerifyWebhook verifies the raw request body signature and normalizes the event.
	ParseAndVerifyWebhook(rawBody []byte, headers http.Header) (*WebhookEvent, error)
	// FetchOrderStatus pulls the latest settlement state directly from the provider for reconciliation.
	FetchOrderStatus(ctx context.Context, providerOrderID string) (*WebhookEvent, error)
}
