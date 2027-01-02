package billing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/email"
	paymentadapter "github.com/vivek6201/biolynq/internal/adapters/payment"
	"github.com/vivek6201/biolynq/internal/models"
	couponrepo "github.com/vivek6201/biolynq/internal/repository/coupon"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	paymentrepo "github.com/vivek6201/biolynq/internal/repository/payment"
	planrepo "github.com/vivek6201/biolynq/internal/repository/plan"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

const (
	reconcileMinAge     = 10 * time.Minute
	reconcileMaxAge     = 48 * time.Hour
	expireAfterAge      = 24 * time.Hour
	getOrderPullDelay   = 10 * time.Second
)

// Service orchestrates provider-agnostic checkout, webhook-driven plan upgrades,
// payment history, and pending-order reconciliation.
type Service struct {
	payments    paymentrepo.Repository
	plans       planrepo.Repository
	coupons     couponrepo.Repository
	registry    *paymentadapter.Registry
	cache       cache.Store
	keys        cache.Keys
	emailSender email.Sender
}

// NewService constructs a billing Service.
func NewService(
	payments paymentrepo.Repository,
	plans planrepo.Repository,
	registry *paymentadapter.Registry,
	cacheStore cache.Store,
) *Service {
	return &Service{
		payments: payments,
		plans:    plans,
		registry: registry,
		cache:    cacheStore,
	}
}

// WithEmailSender attaches an optional async email sender for payment receipts.
func (s *Service) WithEmailSender(sender email.Sender) *Service {
	s.emailSender = sender
	return s
}

// CreateCheckout creates a pending DB payment row and initializes an order with the active provider.
func (s *Service) CreateCheckout(ctx context.Context, userID uuid.UUID, userEmail, userName string, in CheckoutInput) (*CheckoutResult, error) {
	if s.registry == nil {
		return nil, ErrPaymentsDisabled
	}
	provider, ok := s.registry.Default()
	if !ok {
		return nil, ErrPaymentsDisabled
	}

	in.PlanSlug = strings.ToLower(strings.TrimSpace(in.PlanSlug))
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}

	plan, err := s.plans.FindPlanBySlug(ctx, in.PlanSlug)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}

	amountPaise, err := calculateAmountPaise(plan, in.DurationMonths)
	if err != nil {
		return nil, err
	}

	var appliedCode *string
	discountPaise := 0
	if rawCode := strings.TrimSpace(in.CouponCode); rawCode != "" {
		if s.coupons == nil {
			return nil, fmt.Errorf("%w: promo codes are not available", shared.ErrInvalidInput)
		}
		c, disc, err := s.evaluateDiscountCoupon(ctx, userID, rawCode, plan.Slug, in.DurationMonths, amountPaise, time.Now().UTC())
		if err != nil {
			return nil, err
		}
		code := c.Code
		appliedCode = &code
		discountPaise = disc
		amountPaise -= disc
		if amountPaise < 0 {
			amountPaise = 0
		}
	}

	p := &models.Payment{
		ID:             uuid.New(),
		UserID:         userID,
		PlanID:         plan.ID,
		PlanSlug:       plan.Slug,
		DurationMonths: in.DurationMonths,
		AmountPaise:    amountPaise,
		DiscountPaise:  discountPaise,
		CouponCode:     appliedCode,
		Currency:       currencyINR,
		Status:         models.PaymentStatusPending,
		Provider:       provider.Name(),
	}
	if err := s.payments.Create(ctx, p); err != nil {
		return nil, err
	}

	// If a 100%-off coupon brings the total to ₹0, settle immediately without calling Razorpay.
	if amountPaise == 0 {
		fakeOrder := "coupon_free_" + p.ID.String()[:12]
		if err := s.payments.UpdateProviderOrder(ctx, p.ID, "coupon", fakeOrder); err != nil {
			return nil, err
		}
		res, err := s.payments.MarkPaidAndUpgrade(ctx, paymentrepo.MarkPaidParams{
			Provider:            "coupon",
			ProviderOrderID:     fakeOrder,
			AmountPaise:         0,
			Currency:            currencyINR,
			EnforceCouponLimits: true,
			Now:                 time.Now().UTC(),
		})
		if err != nil {
			_ = s.payments.MarkFailedByID(ctx, p.ID, err.Error())
			switch {
			case errors.Is(err, couponrepo.ErrCouponInactive),
				errors.Is(err, couponrepo.ErrCouponNotStarted),
				errors.Is(err, couponrepo.ErrCouponExpired),
				errors.Is(err, couponrepo.ErrCouponExhausted),
				errors.Is(err, couponrepo.ErrCouponUserLimit),
				errors.Is(err, couponrepo.ErrCouponFirstOrderOnly):
				return nil, fmt.Errorf("%w: %s", shared.ErrInvalidInput, rootCauseMessage(err))
			default:
				return nil, err
			}
		}
		if s.cache != nil {
			for _, h := range res.RevokedTokenHashes {
				if h != "" {
					_ = s.cache.Delete(ctx, s.keys.Build("sess", "user", h))
				}
			}
		}
		codeStr := ""
		if appliedCode != nil {
			codeStr = *appliedCode
		}
		return &CheckoutResult{
			OrderID:         p.ID,
			Provider:        "coupon",
			ProviderOrderID: fakeOrder,
			PlanSlug:        p.PlanSlug,
			DurationMonths:  p.DurationMonths,
			AmountPaise:     0,
			DiscountPaise:   discountPaise,
			CouponCode:      codeStr,
			Currency:        p.Currency,
			Status:          string(models.PaymentStatusPaid),
			ClientPayload:   map[string]any{"mode": "free_coupon"},
		}, nil
	}

	session, err := provider.CreateCheckout(ctx, paymentadapter.CheckoutRequest{
		OrderID:        p.ID.String(),
		AmountPaise:    amountPaise,
		Currency:       currencyINR,
		PlanSlug:       plan.Slug,
		DurationMonths: in.DurationMonths,
		UserID:         userID.String(),
		UserEmail:      userEmail,
		UserName:       userName,
		Description:    fmt.Sprintf("BioLynq %s (%d month%s)", plan.Name, in.DurationMonths, plural(in.DurationMonths)),
	})
	if err != nil {
		_ = s.payments.MarkFailedByID(ctx, p.ID, err.Error())
		return nil, fmt.Errorf("create provider checkout: %w", err)
	}

	if err := s.payments.UpdateProviderOrder(ctx, p.ID, session.Provider, session.ProviderOrderID); err != nil {
		return nil, err
	}

	codeStr := ""
	if appliedCode != nil {
		codeStr = *appliedCode
	}
	return &CheckoutResult{
		OrderID:         p.ID,
		Provider:        session.Provider,
		ProviderOrderID: session.ProviderOrderID,
		PlanSlug:        p.PlanSlug,
		DurationMonths:  p.DurationMonths,
		AmountPaise:     p.AmountPaise,
		DiscountPaise:   discountPaise,
		CouponCode:      codeStr,
		Currency:        p.Currency,
		Status:          string(models.PaymentStatusPending),
		ClientPayload:   session.ClientPayload,
	}, nil
}

// GetOrder fetches a creator's payment order. If it is still pending and has a provider order ID,
// it performs an on-demand pull reconciliation against the provider so missed webhooks self-heal.
func (s *Service) GetOrder(ctx context.Context, userID, orderID uuid.UUID) (*PaymentSummary, error) {
	p, err := s.payments.FindByIDAndUser(ctx, orderID, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}

	now := time.Now().UTC()
	if p.Status == models.PaymentStatusPending && p.ProviderOrderID != nil && s.registry != nil && now.Sub(p.CreatedAt) >= getOrderPullDelay {
		if updated, err := s.reconcileOne(ctx, p, now); err == nil && updated != nil {
			p = updated
		}
	}

	summary := toPaymentSummary(p)
	return &summary, nil
}

// ListPayments returns a creator's recent payment history.
func (s *Service) ListPayments(ctx context.Context, userID uuid.UUID, limit int) ([]PaymentSummary, error) {
	rows, err := s.payments.ListByUser(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]PaymentSummary, 0, len(rows))
	for i := range rows {
		out = append(out, toPaymentSummary(&rows[i]))
	}
	return out, nil
}

// HandleWebhook verifies the provider signature against the raw body and idempotently
// applies the normalized settlement event.
func (s *Service) HandleWebhook(ctx context.Context, providerName string, rawBody []byte, headers http.Header) error {
	if s.registry == nil {
		return ErrProviderNotFound
	}
	provider, ok := s.registry.Get(providerName)
	if !ok {
		return ErrProviderNotFound
	}

	event, err := provider.ParseAndVerifyWebhook(rawBody, headers)
	if err != nil {
		if errors.Is(err, paymentadapter.ErrUnsupportedEvent) {
			slog.Info("ignoring unsupported payment webhook event", "provider", providerName, "detail", err.Error())
			return nil
		}
		return err
	}

	return s.applyEvent(ctx, event, time.Now().UTC())
}

// ReconcilePending sweeps stale pending payments and queries their provider directly.
// Safe to run periodically inside the existing maintenance.Worker.
func (s *Service) ReconcilePending(ctx context.Context, now time.Time) error {
	if s.registry == nil {
		return nil
	}
	now = now.UTC()
	rows, err := s.payments.ListPendingBefore(ctx, now.Add(-reconcileMinAge), now.Add(-reconcileMaxAge), 50)
	if err != nil {
		return err
	}
	for i := range rows {
		if _, err := s.reconcileOne(ctx, &rows[i], now); err != nil {
			slog.Warn("payment reconciliation failed", "payment_id", rows[i].ID, "provider", rows[i].Provider, "error", err)
		}
	}
	return nil
}

func (s *Service) reconcileOne(ctx context.Context, p *models.Payment, now time.Time) (*models.Payment, error) {
	if p == nil || p.ProviderOrderID == nil || s.registry == nil {
		return p, nil
	}
	provider, ok := s.registry.Get(p.Provider)
	if !ok {
		return p, nil
	}

	ev, err := provider.FetchOrderStatus(ctx, *p.ProviderOrderID)
	if err != nil {
		return p, err
	}
	if ev.EventType == paymentadapter.EventPending {
		if now.Sub(p.CreatedAt) >= expireAfterAge {
			return s.payments.MarkStatus(ctx, p.Provider, *p.ProviderOrderID, models.PaymentStatusExpired, "", "", "checkout expired before completion")
		}
		return p, nil
	}
	if err := s.applyEvent(ctx, ev, now); err != nil {
		return p, err
	}
	return s.payments.FindByIDAndUser(ctx, p.ID, p.UserID)
}

func (s *Service) applyEvent(ctx context.Context, ev *paymentadapter.WebhookEvent, now time.Time) error {
	if ev == nil || strings.TrimSpace(ev.ProviderOrderID) == "" {
		return fmt.Errorf("%w: missing provider_order_id", shared.ErrInvalidInput)
	}

	switch ev.EventType {
	case paymentadapter.EventPaid:
		res, err := s.payments.MarkPaidAndUpgrade(ctx, paymentrepo.MarkPaidParams{
			Provider:          ev.Provider,
			ProviderOrderID:   ev.ProviderOrderID,
			ProviderPaymentID: ev.ProviderPaymentID,
			ProviderEventID:   ev.EventID,
			AmountPaise:       ev.AmountPaise,
			Currency:          ev.Currency,
			Now:               now,
		})
		if err != nil {
			return err
		}
		if res.AlreadyPaid {
			return nil
		}

		// Evict all active cached session principals so /v1/auth/me reflects the upgrade immediately.
		if s.cache != nil {
			for _, h := range res.RevokedTokenHashes {
				if h != "" {
					_ = s.cache.Delete(ctx, s.keys.Build("sess", "user", h))
				}
			}
		}

		if s.emailSender != nil && res.UserEmail != "" && res.Payment != nil {
			rupees := res.Payment.AmountPaise / 100
			inv := res.Payment.ID.String()[:8]
			if res.Payment.InvoiceNumber != nil && *res.Payment.InvoiceNumber != "" {
				inv = *res.Payment.InvoiceNumber
			}
			_ = s.emailSender.Send(ctx, email.Message{
				To:      res.UserEmail,
				Subject: fmt.Sprintf("BioLynq invoice %s — %s plan active", inv, strings.ToUpper(res.Payment.PlanSlug)),
				Text: fmt.Sprintf(
					"Thank you! Your payment of INR %d for the %s plan (%d month%s) is confirmed.\n\nInvoice: %s\nOrder ID: %s\nValid until: %s\n\nYou can view or print your invoice anytime from your BioLynq Billing page.",
					rupees,
					res.Payment.PlanSlug,
					res.Payment.DurationMonths,
					plural(res.Payment.DurationMonths),
					inv,
					res.Payment.ID.String(),
					res.PlanExpiresAt.UTC().Format("2006-01-02"),
				),
			})
		}

		slog.Info("payment confirmed and user plan upgraded",
			"payment_id", res.Payment.ID,
			"user_id", res.Payment.UserID,
			"plan", res.Payment.PlanSlug,
			"expires_at", res.PlanExpiresAt,
			"provider", ev.Provider,
		)
		return nil

	case paymentadapter.EventFailed:
		_, err := s.payments.MarkStatus(ctx, ev.Provider, ev.ProviderOrderID, models.PaymentStatusFailed, ev.ProviderPaymentID, ev.EventID, ev.FailureReason)
		return err

	case paymentadapter.EventRefunded:
		_, err := s.payments.MarkStatus(ctx, ev.Provider, ev.ProviderOrderID, models.PaymentStatusRefunded, ev.ProviderPaymentID, ev.EventID, "payment refunded")
		return err

	case paymentadapter.EventExpired:
		_, err := s.payments.MarkStatus(ctx, ev.Provider, ev.ProviderOrderID, models.PaymentStatusExpired, ev.ProviderPaymentID, ev.EventID, "checkout expired")
		return err

	default:
		return nil
	}
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
