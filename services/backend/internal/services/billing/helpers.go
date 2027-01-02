package billing

import (
	"fmt"
	"time"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/shared"
)

// calculateAmountPaise computes the authoritative INR amount (in paise) strictly on the server.
// For 12 months we use price_annual_inr (per-month billed annually) * 12 when set,
// otherwise price_monthly_inr * 12. For 1 or 6 months we use price_monthly_inr * months.
func calculateAmountPaise(p *models.Plan, durationMonths int) (int, error) {
	if p == nil {
		return 0, shared.ErrNotFound
	}
	if p.IsDefault || !p.IsActive || !p.IsPublic {
		return 0, fmt.Errorf("%w: plan is not available for purchase", shared.ErrInvalidInput)
	}

	var rupees int
	switch durationMonths {
	case 1, 6:
		rupees = p.PriceMonthlyINR * durationMonths
	case 12:
		if p.PriceAnnualINR > 0 {
			rupees = p.PriceAnnualINR * 12
		} else {
			rupees = p.PriceMonthlyINR * 12
		}
	default:
		return 0, fmt.Errorf("%w: duration_months must be 1, 6, or 12", shared.ErrInvalidInput)
	}

	if rupees <= 0 {
		return 0, fmt.Errorf("%w: plan price must be greater than zero", shared.ErrInvalidInput)
	}
	return rupees * 100, nil
}

func toPaymentSummary(p *models.Payment) PaymentSummary {
	out := PaymentSummary{
		ID:                p.ID,
		PlanSlug:          p.PlanSlug,
		DurationMonths:    p.DurationMonths,
		AmountPaise:       p.AmountPaise,
		DiscountPaise:     p.DiscountPaise,
		CouponCode:        p.CouponCode,
		Currency:          p.Currency,
		Status:            p.Status,
		Provider:          p.Provider,
		ProviderOrderID:   p.ProviderOrderID,
		ProviderPaymentID: p.ProviderPaymentID,
		InvoiceNumber:     p.InvoiceNumber,
		FailureReason:     p.FailureReason,
		CreatedAt:         p.CreatedAt.UTC().Format(time.RFC3339),
	}
	if p.PaidAt != nil {
		s := p.PaidAt.UTC().Format(time.RFC3339)
		out.PaidAt = &s
	}
	if p.PlanExpiresAt != nil {
		s := p.PlanExpiresAt.UTC().Format(time.RFC3339)
		out.PlanExpiresAt = &s
	}
	return out
}
