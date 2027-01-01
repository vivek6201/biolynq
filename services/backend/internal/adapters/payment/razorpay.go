package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const razorpayDefaultBaseURL = "https://api.razorpay.com/v1"

// RazorpayConfig configures the Razorpay payment gateway adapter.
type RazorpayConfig struct {
	KeyID         string
	KeySecret     string
	WebhookSecret string
	BaseURL       string
	HTTPClient    *http.Client
}

// RazorpayProvider implements Provider using Razorpay's Orders API and HMAC-SHA256 webhooks.
type RazorpayProvider struct {
	keyID         string
	keySecret     string
	webhookSecret string
	baseURL       string
	client        *http.Client
}

// NewRazorpayProvider constructs a RazorpayProvider.
func NewRazorpayProvider(cfg RazorpayConfig) *RazorpayProvider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = razorpayDefaultBaseURL
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &RazorpayProvider{
		keyID:         strings.TrimSpace(cfg.KeyID),
		keySecret:     strings.TrimSpace(cfg.KeySecret),
		webhookSecret: strings.TrimSpace(cfg.WebhookSecret),
		baseURL:       baseURL,
		client:        client,
	}
}

// Name returns "razorpay".
func (p *RazorpayProvider) Name() string { return "razorpay" }

type razorpayOrderRequest struct {
	Amount   int               `json:"amount"`
	Currency string            `json:"currency"`
	Receipt  string            `json:"receipt"`
	Notes    map[string]string `json:"notes,omitempty"`
}

type razorpayOrderResponse struct {
	ID       string `json:"id"`
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

// CreateCheckout calls Razorpay POST /v1/orders and returns the Checkout.js client payload.
func (p *RazorpayProvider) CreateCheckout(ctx context.Context, req CheckoutRequest) (*CheckoutSession, error) {
	notes := make(map[string]string, len(req.Notes)+3)
	for k, v := range req.Notes {
		notes[k] = v
	}
	notes["order_id"] = req.OrderID
	notes["plan_slug"] = req.PlanSlug
	notes["user_id"] = req.UserID

	body, err := json.Marshal(razorpayOrderRequest{
		Amount:   req.AmountPaise,
		Currency: strings.ToUpper(strings.TrimSpace(req.Currency)),
		Receipt:  req.OrderID,
		Notes:    notes,
	})
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/orders", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.SetBasicAuth(p.keyID, p.keySecret)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("razorpay create order: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("razorpay create order status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var order razorpayOrderResponse
	if err := json.Unmarshal(respBody, &order); err != nil {
		return nil, fmt.Errorf("decode razorpay order: %w", err)
	}
	if order.ID == "" {
		return nil, fmt.Errorf("razorpay returned empty order id")
	}

	prefill := map[string]string{
		"email": req.UserEmail,
	}
	if name := strings.TrimSpace(req.UserName); name != "" {
		prefill["name"] = name
	}
	if phone := strings.TrimSpace(req.UserPhone); phone != "" {
		prefill["contact"] = phone
	}

	return &CheckoutSession{
		Provider:        p.Name(),
		ProviderOrderID: order.ID,
		AmountPaise:     order.Amount,
		Currency:        order.Currency,
		ClientPayload: map[string]any{
			"key":         p.keyID,
			"order_id":    order.ID,
			"amount":      order.Amount,
			"currency":    order.Currency,
			"name":        "BioLynq",
			"description": req.Description,
			"prefill":     prefill,
			"readonly": map[string]bool{
				"email": req.UserEmail != "",
			},
		},
	}, nil
}

type razorpayWebhookBody struct {
	Event   string `json:"event"`
	Payload struct {
		Payment struct {
			Entity struct {
				ID               string `json:"id"`
				OrderID          string `json:"order_id"`
				Amount           int    `json:"amount"`
				Currency         string `json:"currency"`
				Status           string `json:"status"`
				ErrorDescription string `json:"error_description"`
			} `json:"entity"`
		} `json:"payment"`
		Order struct {
			Entity struct {
				ID       string `json:"id"`
				Amount   int    `json:"amount"`
				Currency string `json:"currency"`
				Status   string `json:"status"`
			} `json:"entity"`
		} `json:"order"`
		Refund struct {
			Entity struct {
				ID        string `json:"id"`
				PaymentID string `json:"payment_id"`
				Amount    int    `json:"amount"`
				Currency  string `json:"currency"`
			} `json:"entity"`
		} `json:"refund"`
	} `json:"payload"`
}

// ParseAndVerifyWebhook verifies X-Razorpay-Signature against rawBody and normalizes the event.
func (p *RazorpayProvider) ParseAndVerifyWebhook(rawBody []byte, headers http.Header) (*WebhookEvent, error) {
	sig := strings.TrimSpace(headers.Get("X-Razorpay-Signature"))
	if p.webhookSecret == "" || sig == "" {
		return nil, ErrInvalidSignature
	}
	mac := hmac.New(sha256.New, []byte(p.webhookSecret))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return nil, ErrInvalidSignature
	}

	var body razorpayWebhookBody
	if err := json.Unmarshal(rawBody, &body); err != nil {
		return nil, fmt.Errorf("decode razorpay webhook: %w", err)
	}

	eventID := strings.TrimSpace(headers.Get("X-Razorpay-Event-Id"))
	pay := body.Payload.Payment.Entity
	ord := body.Payload.Order.Entity

	switch body.Event {
	case "payment.captured", "order.paid":
		orderID := pay.OrderID
		if orderID == "" {
			orderID = ord.ID
		}
		amount := pay.Amount
		if amount == 0 {
			amount = ord.Amount
		}
		currency := pay.Currency
		if currency == "" {
			currency = ord.Currency
		}
		return &WebhookEvent{
			EventID:           eventID,
			EventType:         EventPaid,
			Provider:          p.Name(),
			ProviderOrderID:   orderID,
			ProviderPaymentID: pay.ID,
			AmountPaise:       amount,
			Currency:          strings.ToUpper(strings.TrimSpace(currency)),
			RawPayload:        rawBody,
		}, nil
	case "payment.failed":
		return &WebhookEvent{
			EventID:           eventID,
			EventType:         EventFailed,
			Provider:          p.Name(),
			ProviderOrderID:   pay.OrderID,
			ProviderPaymentID: pay.ID,
			AmountPaise:       pay.Amount,
			Currency:          strings.ToUpper(strings.TrimSpace(pay.Currency)),
			FailureReason:     strings.TrimSpace(pay.ErrorDescription),
			RawPayload:        rawBody,
		}, nil
	case "refund.processed":
		return &WebhookEvent{
			EventID:           eventID,
			EventType:         EventRefunded,
			Provider:          p.Name(),
			ProviderOrderID:   pay.OrderID,
			ProviderPaymentID: body.Payload.Refund.Entity.PaymentID,
			AmountPaise:       body.Payload.Refund.Entity.Amount,
			Currency:          strings.ToUpper(strings.TrimSpace(body.Payload.Refund.Entity.Currency)),
			RawPayload:        rawBody,
		}, nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedEvent, body.Event)
	}
}

type razorpayOrderPaymentsResponse struct {
	Items []struct {
		ID               string `json:"id"`
		OrderID          string `json:"order_id"`
		Amount           int    `json:"amount"`
		Currency         string `json:"currency"`
		Status           string `json:"status"`
		ErrorDescription string `json:"error_description"`
	} `json:"items"`
}

// FetchOrderStatus queries Razorpay GET /v1/orders/:id/payments for reconciliation.
func (p *RazorpayProvider) FetchOrderStatus(ctx context.Context, providerOrderID string) (*WebhookEvent, error) {
	endpoint := fmt.Sprintf("%s/orders/%s/payments", p.baseURL, url.PathEscape(providerOrderID))
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	httpReq.SetBasicAuth(p.keyID, p.keySecret)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("razorpay fetch order payments: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("razorpay fetch order status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var out razorpayOrderPaymentsResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("decode razorpay payments: %w", err)
	}

	var lastFailed *WebhookEvent
	for _, item := range out.Items {
		switch item.Status {
		case "captured":
			return &WebhookEvent{
				EventType:         EventPaid,
				Provider:          p.Name(),
				ProviderOrderID:   providerOrderID,
				ProviderPaymentID: item.ID,
				AmountPaise:       item.Amount,
				Currency:          strings.ToUpper(strings.TrimSpace(item.Currency)),
			}, nil
		case "refunded":
			return &WebhookEvent{
				EventType:         EventRefunded,
				Provider:          p.Name(),
				ProviderOrderID:   providerOrderID,
				ProviderPaymentID: item.ID,
				AmountPaise:       item.Amount,
				Currency:          strings.ToUpper(strings.TrimSpace(item.Currency)),
			}, nil
		case "failed":
			lastFailed = &WebhookEvent{
				EventType:         EventFailed,
				Provider:          p.Name(),
				ProviderOrderID:   providerOrderID,
				ProviderPaymentID: item.ID,
				AmountPaise:       item.Amount,
				Currency:          strings.ToUpper(strings.TrimSpace(item.Currency)),
				FailureReason:     strings.TrimSpace(item.ErrorDescription),
			}
		}
	}
	if lastFailed != nil {
		return lastFailed, nil
	}
	return &WebhookEvent{
		EventType:       EventPending,
		Provider:        p.Name(),
		ProviderOrderID: providerOrderID,
	}, nil
}
