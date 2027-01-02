package services_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	paymentadapter "github.com/vivek6201/biolynq/internal/adapters/payment"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	paymentrepo "github.com/vivek6201/biolynq/internal/repository/payment"
	billingsvc "github.com/vivek6201/biolynq/internal/services/billing"
	"github.com/vivek6201/biolynq/internal/shared"
)

type memPlanRepoForBilling struct {
	plans map[string]*models.Plan
}

func (m *memPlanRepoForBilling) ListFeatures(_ context.Context) ([]models.Feature, error) {
	return nil, nil
}
func (m *memPlanRepoForBilling) FindFeatureByKey(_ context.Context, _ string) (*models.Feature, error) {
	return nil, dberr.ErrNotFound
}
func (m *memPlanRepoForBilling) CreateFeature(_ context.Context, _ *models.Feature) error { return nil }
func (m *memPlanRepoForBilling) UpdateFeature(_ context.Context, _ *models.Feature) error { return nil }
func (m *memPlanRepoForBilling) FeaturesExist(_ context.Context, _ []string) (bool, error) {
	return true, nil
}
func (m *memPlanRepoForBilling) ListPlans(_ context.Context, _, _ bool) ([]models.Plan, error) {
	return nil, nil
}
func (m *memPlanRepoForBilling) FindPlanByID(_ context.Context, _ uuid.UUID) (*models.Plan, error) {
	return nil, dberr.ErrNotFound
}
func (m *memPlanRepoForBilling) FindPlanBySlug(_ context.Context, slug string) (*models.Plan, error) {
	p, ok := m.plans[strings.ToLower(slug)]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	return p, nil
}
func (m *memPlanRepoForBilling) CreatePlan(_ context.Context, _ *models.Plan, _ []models.PlanFeature) error {
	return nil
}
func (m *memPlanRepoForBilling) UpdatePlan(_ context.Context, _ *models.Plan, _ bool, _ []models.PlanFeature) error {
	return nil
}
func (m *memPlanRepoForBilling) DeletePlan(_ context.Context, _ uuid.UUID) error { return nil }
func (m *memPlanRepoForBilling) CountUsersOnPlan(_ context.Context, _ string) (int64, error) {
	return 0, nil
}
func (m *memPlanRepoForBilling) AssignUserPlan(_ context.Context, _ uuid.UUID, _ string, _ *time.Time) ([]string, error) {
	return nil, nil
}

type memPaymentRepo struct {
	byID       map[uuid.UUID]*models.Payment
	byOrder    map[string]*models.Payment
	users      map[uuid.UUID]*models.User
	upgradeCnt int
}

func newMemPaymentRepo() *memPaymentRepo {
	return &memPaymentRepo{
		byID:    make(map[uuid.UUID]*models.Payment),
		byOrder: make(map[string]*models.Payment),
		users:   make(map[uuid.UUID]*models.User),
	}
}

func (m *memPaymentRepo) Create(_ context.Context, p *models.Payment) error {
	cp := *p
	m.byID[cp.ID] = &cp
	return nil
}

func (m *memPaymentRepo) UpdateProviderOrder(_ context.Context, id uuid.UUID, provider, providerOrderID string) error {
	p, ok := m.byID[id]
	if !ok {
		return dberr.ErrNotFound
	}
	p.Provider = provider
	p.ProviderOrderID = &providerOrderID
	m.byOrder[provider+":"+providerOrderID] = p
	return nil
}

func (m *memPaymentRepo) FindByIDAndUser(_ context.Context, id, userID uuid.UUID) (*models.Payment, error) {
	p, ok := m.byID[id]
	if !ok || p.UserID != userID {
		return nil, dberr.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (m *memPaymentRepo) FindByProviderOrder(_ context.Context, provider, providerOrderID string) (*models.Payment, error) {
	p, ok := m.byOrder[provider+":"+providerOrderID]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (m *memPaymentRepo) ListByUser(_ context.Context, userID uuid.UUID, _ int) ([]models.Payment, error) {
	var out []models.Payment
	for _, p := range m.byID {
		if p.UserID == userID {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (m *memPaymentRepo) ListPendingBefore(_ context.Context, createdBefore, createdAfter time.Time, _ int) ([]models.Payment, error) {
	var out []models.Payment
	for _, p := range m.byID {
		if p.Status == models.PaymentStatusPending && p.ProviderOrderID != nil &&
			!p.CreatedAt.After(createdBefore) && !p.CreatedAt.Before(createdAfter) {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (m *memPaymentRepo) MarkPaidAndUpgrade(_ context.Context, params paymentrepo.MarkPaidParams) (*paymentrepo.MarkPaidResult, error) {
	p, ok := m.byOrder[params.Provider+":"+params.ProviderOrderID]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	if p.Status == models.PaymentStatusPaid || p.Status == models.PaymentStatusRefunded {
		return &paymentrepo.MarkPaidResult{Payment: p, AlreadyPaid: true}, nil
	}
	if params.AmountPaise != p.AmountPaise || params.Currency != p.Currency {
		return nil, paymentrepo.ErrAmountMismatch
	}
	u := m.users[p.UserID]
	base := params.Now.UTC()
	if u.EffectivePlan() == p.PlanSlug && u.PlanExpiresAt != nil && u.PlanExpiresAt.After(base) {
		base = u.PlanExpiresAt.UTC()
	}
	exp := base.AddDate(0, p.DurationMonths, 0)
	p.Status = models.PaymentStatusPaid
	p.PaidAt = &params.Now
	p.PlanExpiresAt = &exp
	payID := params.ProviderPaymentID
	p.ProviderPaymentID = &payID
	if p.InvoiceNumber == nil {
		inv := "BL-2027-00001"
		p.InvoiceNumber = &inv
	}
	u.Plan = p.PlanSlug
	u.PlanExpiresAt = &exp
	m.upgradeCnt++
	return &paymentrepo.MarkPaidResult{
		Payment:       p,
		UserEmail:     u.Email,
		PlanExpiresAt: exp,
	}, nil
}

func (m *memPaymentRepo) MarkStatus(_ context.Context, provider, providerOrderID string, status models.PaymentStatus, _, _, failureReason string) (*models.Payment, error) {
	p, ok := m.byOrder[provider+":"+providerOrderID]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	if p.Status == models.PaymentStatusPaid && (status == models.PaymentStatusFailed || status == models.PaymentStatusExpired) {
		return p, nil
	}
	p.Status = status
	p.FailureReason = failureReason
	return p, nil
}

func (m *memPaymentRepo) MarkFailedByID(_ context.Context, id uuid.UUID, failureReason string) error {
	p, ok := m.byID[id]
	if !ok {
		return dberr.ErrNotFound
	}
	p.Status = models.PaymentStatusFailed
	p.FailureReason = failureReason
	return nil
}

func (m *memPaymentRepo) FindByID(_ context.Context, id uuid.UUID) (*paymentrepo.AdminPaymentRow, error) {
	p, ok := m.byID[id]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	email := ""
	if u, ok := m.users[p.UserID]; ok {
		email = u.Email
	}
	return &paymentrepo.AdminPaymentRow{Payment: *p, UserEmail: email}, nil
}

func (m *memPaymentRepo) ListAdmin(_ context.Context, _ paymentrepo.AdminPaymentFilter) ([]paymentrepo.AdminPaymentRow, int64, error) {
	var out []paymentrepo.AdminPaymentRow
	for _, p := range m.byID {
		email := ""
		if u, ok := m.users[p.UserID]; ok {
			email = u.Email
		}
		out = append(out, paymentrepo.AdminPaymentRow{Payment: *p, UserEmail: email})
	}
	return out, int64(len(out)), nil
}

func (m *memPaymentRepo) GetStats(_ context.Context) (paymentrepo.AdminPaymentStats, error) {
	var s paymentrepo.AdminPaymentStats
	for _, p := range m.byID {
		switch p.Status {
		case models.PaymentStatusPaid:
			s.PaidCount++
			s.TotalRevenuePaise += int64(p.AmountPaise)
		case models.PaymentStatusPending:
			s.PendingCount++
		case models.PaymentStatusFailed:
			s.FailedCount++
		case models.PaymentStatusRefunded:
			s.RefundedCount++
		}
	}
	return s, nil
}

func (m *memPaymentRepo) MarkRefundedByID(_ context.Context, id uuid.UUID, reason string, revertToFree bool) (*models.Payment, []string, error) {
	p, ok := m.byID[id]
	if !ok {
		return nil, nil, dberr.ErrNotFound
	}
	p.Status = models.PaymentStatusRefunded
	p.FailureReason = reason
	if revertToFree {
		if u, ok := m.users[p.UserID]; ok {
			u.Plan = models.UserPlanFree
			u.PlanExpiresAt = nil
		}
	}
	return p, nil, nil
}

func TestBillingCheckoutWebhookIdempotencyAndReconcile(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	payRepo := newMemPaymentRepo()
	payRepo.users[userID] = &models.User{
		ID:     userID,
		Email:  "creator@example.com",
		Status: models.UserStatusActive,
		Plan:   models.UserPlanFree,
	}

	planRepo := &memPlanRepoForBilling{
		plans: map[string]*models.Plan{
			"free": {ID: uuid.New(), Slug: "free", IsDefault: true, IsActive: true, IsPublic: true},
			"pro": {
				ID:              uuid.New(),
				Slug:            "pro",
				Name:            "Pro",
				PriceMonthlyINR: 399,
				PriceAnnualINR:  299,
				IsDefault:       false,
				IsActive:        true,
				IsPublic:        true,
			},
		},
	}

	mockPG := paymentadapter.NewMockProvider("test-secret")
	registry := paymentadapter.NewRegistry()
	registry.Register(mockPG)
	svc := billingsvc.NewService(payRepo, planRepo, registry, nil)

	// Reject purchasing the default free plan.
	if _, err := svc.CreateCheckout(ctx, userID, "creator@example.com", "creator", billingsvc.CheckoutInput{
		PlanSlug:       "free",
		DurationMonths: 1,
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected free plan rejected, got %v", err)
	}

	// 12-month checkout computes price server-side using PriceAnnualINR * 12.
	checkout, err := svc.CreateCheckout(ctx, userID, "creator@example.com", "creator", billingsvc.CheckoutInput{
		PlanSlug:       "pro",
		DurationMonths: 12,
	})
	if err != nil {
		t.Fatalf("CreateCheckout: %v", err)
	}
	if checkout.AmountPaise != 299*12*100 || checkout.Currency != "INR" {
		t.Fatalf("unexpected checkout amount: %d %s", checkout.AmountPaise, checkout.Currency)
	}

	// Reject invalid webhook signature.
	raw, _ := json.Marshal(map[string]any{
		"event_id":            "evt_1",
		"event_type":          "payment.paid",
		"provider_order_id":   checkout.ProviderOrderID,
		"provider_payment_id": "pay_1",
		"amount_paise":        checkout.AmountPaise,
		"currency":            "INR",
	})
	badHeaders := http.Header{paymentadapter.MockSignatureHeader: []string{"bad-sig"}}
	if err := svc.HandleWebhook(ctx, "mock", raw, badHeaders); !errors.Is(err, paymentadapter.ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}

	// Reject tampered amount even with a valid signature.
	tamperedRaw, _ := json.Marshal(map[string]any{
		"event_id":            "evt_tampered",
		"event_type":          "payment.paid",
		"provider_order_id":   checkout.ProviderOrderID,
		"provider_payment_id": "pay_tampered",
		"amount_paise":        100,
		"currency":            "INR",
	})
	tamperedHeaders := http.Header{paymentadapter.MockSignatureHeader: []string{mockPG.SignPayload(tamperedRaw)}}
	if err := svc.HandleWebhook(ctx, "mock", tamperedRaw, tamperedHeaders); !errors.Is(err, paymentrepo.ErrAmountMismatch) {
		t.Fatalf("expected ErrAmountMismatch, got %v", err)
	}

	// Valid webhook upgrades user plan.
	goodHeaders := http.Header{paymentadapter.MockSignatureHeader: []string{mockPG.SignPayload(raw)}}
	if err := svc.HandleWebhook(ctx, "mock", raw, goodHeaders); err != nil {
		t.Fatalf("HandleWebhook valid: %v", err)
	}
	if payRepo.users[userID].Plan != "pro" || payRepo.upgradeCnt != 1 {
		t.Fatalf("expected user upgraded once to pro, got plan=%s upgrades=%d", payRepo.users[userID].Plan, payRepo.upgradeCnt)
	}

	// Duplicate webhook is strictly idempotent (no second expiry extension).
	if err := svc.HandleWebhook(ctx, "mock", raw, goodHeaders); err != nil {
		t.Fatalf("HandleWebhook duplicate: %v", err)
	}
	if payRepo.upgradeCnt != 1 {
		t.Fatalf("expected duplicate webhook ignored, upgradeCnt=%d", payRepo.upgradeCnt)
	}

	// Reconciliation upgrades a missed-webhook pending order (e.g. user closed browser).
	checkout2, err := svc.CreateCheckout(ctx, userID, "creator@example.com", "creator", billingsvc.CheckoutInput{
		PlanSlug:       "pro",
		DurationMonths: 1,
	})
	if err != nil {
		t.Fatalf("CreateCheckout 2: %v", err)
	}
	firstExpiry := *payRepo.users[userID].PlanExpiresAt
	payRepo.byID[checkout2.OrderID].CreatedAt = time.Now().UTC().Add(-20 * time.Minute)
	mockPG.SetOrderStatus(&paymentadapter.WebhookEvent{
		EventType:         paymentadapter.EventPaid,
		ProviderOrderID:   checkout2.ProviderOrderID,
		ProviderPaymentID: "pay_2",
		AmountPaise:       checkout2.AmountPaise,
		Currency:          "INR",
	})
	if err := svc.ReconcilePending(ctx, time.Now().UTC()); err != nil {
		t.Fatalf("ReconcilePending: %v", err)
	}
	if !payRepo.users[userID].PlanExpiresAt.After(firstExpiry) {
		t.Fatalf("expected renewal to stack expiry past %v, got %v", firstExpiry, *payRepo.users[userID].PlanExpiresAt)
	}

	// Cross-user access to another user's order is denied.
	if _, err := svc.GetOrder(ctx, uuid.New(), checkout.OrderID); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected cross-user GetOrder denied, got %v", err)
	}

	// Invoice renders for paid orders and denies unpaid/cross-user access.
	invNum, htmlBody, err := svc.GetInvoiceHTML(ctx, userID, checkout.OrderID, "creator@example.com")
	if err != nil {
		t.Fatalf("GetInvoiceHTML: %v", err)
	}
	if invNum != "BL-2027-00001" || !strings.Contains(htmlBody, "BL-2027-00001") || !strings.Contains(htmlBody, "creator@example.com") {
		t.Fatalf("unexpected invoice output: num=%q", invNum)
	}
	if _, _, err := svc.GetInvoiceHTML(ctx, uuid.New(), checkout.OrderID, "other@example.com"); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected cross-user GetInvoiceHTML denied, got %v", err)
	}
}

func TestRazorpayWebhookSignatureVerification(t *testing.T) {
	secret := "rzp_wh_secret"
	rzp := paymentadapter.NewRazorpayProvider(paymentadapter.RazorpayConfig{
		KeyID:         "rzp_test_123",
		KeySecret:     "rzp_secret_123",
		WebhookSecret: secret,
	})

	body := []byte(`{"event":"payment.captured","payload":{"payment":{"entity":{"id":"pay_abc","order_id":"order_xyz","amount":19900,"currency":"INR","status":"captured"}}}}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))

	ev, err := rzp.ParseAndVerifyWebhook(body, http.Header{
		"X-Razorpay-Signature": []string{sig},
		"X-Razorpay-Event-Id":  []string{"evt_rzp_1"},
	})
	if err != nil {
		t.Fatalf("ParseAndVerifyWebhook: %v", err)
	}
	if ev.EventType != paymentadapter.EventPaid || ev.ProviderOrderID != "order_xyz" || ev.AmountPaise != 19900 {
		t.Fatalf("unexpected event: %+v", ev)
	}
}
