package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// MockSignatureHeader is the header used to sign simulated mock webhooks.
const MockSignatureHeader = "X-Mock-Signature"

// MockProvider is a local dev/test payment adapter that mimics order creation,
// HMAC-SHA256 webhook verification, and status polling without external API calls.
type MockProvider struct {
	webhookSecret string
	mu            sync.RWMutex
	statuses      map[string]*WebhookEvent
}

// NewMockProvider creates a MockProvider using webhookSecret for HMAC verification.
func NewMockProvider(webhookSecret string) *MockProvider {
	if strings.TrimSpace(webhookSecret) == "" {
		webhookSecret = "mock-webhook-secret"
	}
	return &MockProvider{
		webhookSecret: webhookSecret,
		statuses:      make(map[string]*WebhookEvent),
	}
}

// Name returns "mock".
func (m *MockProvider) Name() string { return "mock" }

// SetOrderStatus overrides the status returned by FetchOrderStatus (used in tests).
func (m *MockProvider) SetOrderStatus(ev *WebhookEvent) {
	if ev == nil || ev.ProviderOrderID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *ev
	cp.Provider = m.Name()
	m.statuses[ev.ProviderOrderID] = &cp
}

// SignPayload returns the hex HMAC-SHA256 signature expected by ParseAndVerifyWebhook.
func (m *MockProvider) SignPayload(rawBody []byte) string {
	mac := hmac.New(sha256.New, []byte(m.webhookSecret))
	mac.Write(rawBody)
	return hex.EncodeToString(mac.Sum(nil))
}

// CreateCheckout returns a synthetic order session for local testing.
func (m *MockProvider) CreateCheckout(_ context.Context, req CheckoutRequest) (*CheckoutSession, error) {
	orderID := "mock_order_" + uuid.NewString()[:12]
	m.mu.Lock()
	m.statuses[orderID] = &WebhookEvent{
		EventType:       EventPending,
		Provider:        m.Name(),
		ProviderOrderID: orderID,
		AmountPaise:     req.AmountPaise,
		Currency:        req.Currency,
	}
	m.mu.Unlock()

	return &CheckoutSession{
		Provider:        m.Name(),
		ProviderOrderID: orderID,
		AmountPaise:     req.AmountPaise,
		Currency:        req.Currency,
		ClientPayload: map[string]any{
			"mode":     "mock",
			"order_id": orderID,
			"amount":   req.AmountPaise,
			"currency": req.Currency,
		},
	}, nil
}

type mockWebhookPayload struct {
	EventID           string `json:"event_id"`
	EventType         string `json:"event_type"`
	ProviderOrderID   string `json:"provider_order_id"`
	ProviderPaymentID string `json:"provider_payment_id"`
	AmountPaise       int    `json:"amount_paise"`
	Currency          string `json:"currency"`
	FailureReason     string `json:"failure_reason"`
}

// ParseAndVerifyWebhook verifies X-Mock-Signature and normalizes the payload.
func (m *MockProvider) ParseAndVerifyWebhook(rawBody []byte, headers http.Header) (*WebhookEvent, error) {
	sig := strings.TrimSpace(headers.Get(MockSignatureHeader))
	expected := m.SignPayload(rawBody)
	if sig == "" || !hmac.Equal([]byte(sig), []byte(expected)) {
		return nil, ErrInvalidSignature
	}

	var payload mockWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return nil, fmt.Errorf("decode mock webhook: %w", err)
	}
	evType := EventType(strings.ToLower(strings.TrimSpace(payload.EventType)))
	switch evType {
	case EventPaid, EventFailed, EventRefunded, EventExpired:
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedEvent, payload.EventType)
	}

	return &WebhookEvent{
		EventID:           payload.EventID,
		EventType:         evType,
		Provider:          m.Name(),
		ProviderOrderID:   payload.ProviderOrderID,
		ProviderPaymentID: payload.ProviderPaymentID,
		AmountPaise:       payload.AmountPaise,
		Currency:          strings.ToUpper(strings.TrimSpace(payload.Currency)),
		FailureReason:     payload.FailureReason,
		RawPayload:        rawBody,
	}, nil
}

// FetchOrderStatus returns the latest synthetic status stored for providerOrderID.
func (m *MockProvider) FetchOrderStatus(_ context.Context, providerOrderID string) (*WebhookEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ev, ok := m.statuses[providerOrderID]
	if !ok {
		return nil, fmt.Errorf("mock order %q not found", providerOrderID)
	}
	cp := *ev
	return &cp, nil
}
