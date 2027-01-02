package billing

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/shared/htmltemplate"
)

// ErrInvoiceNotReady is returned when requesting an invoice for an unpaid payment.
var ErrInvoiceNotReady = errors.New("invoice is only available for paid orders")

type receiptTemplateData struct {
	DocTitle       string
	Badge          string
	DocumentNumber string
	CustomerEmail  string
	DateLabel      string
	DateFormatted  string
	PrimaryIDLabel string
	PrimaryIDValue string
	ReferenceLabel string
	ReferenceValue string
	Currency       string
	ItemTitle      string
	ItemSubtitle   string
	PeriodLabel    string
	SubtotalINR    string
	DiscountLabel  string
	DiscountINR    string
	TotalLabel     string
	TotalINR       string
	FooterNote     string
}

func formatINRPaise(paise int) string {
	rupees := float64(paise) / 100.0
	if paise%100 != 0 {
		return fmt.Sprintf("₹%.2f", rupees)
	}
	return fmt.Sprintf("₹%.0f", rupees)
}

// GetInvoiceHTML returns a clean, print-ready HTML invoice for a paid order owned by userID.
func (s *Service) GetInvoiceHTML(ctx context.Context, userID, paymentID uuid.UUID, customerEmail string) (string, string, error) {
	p, err := s.payments.FindByIDAndUser(ctx, paymentID, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return "", "", shared.ErrNotFound
		}
		return "", "", err
	}
	if p.Status != models.PaymentStatusPaid || p.PaidAt == nil {
		return "", "", ErrInvoiceNotReady
	}

	planName := strings.ToUpper(p.PlanSlug)
	if pl, err := s.plans.FindPlanBySlug(ctx, p.PlanSlug); err == nil && strings.TrimSpace(pl.Name) != "" {
		planName = pl.Name
	}

	invNum := p.ID.String()[:8]
	if p.InvoiceNumber != nil && strings.TrimSpace(*p.InvoiceNumber) != "" {
		invNum = *p.InvoiceNumber
	}

	payRef := "—"
	if p.ProviderPaymentID != nil && *p.ProviderPaymentID != "" {
		payRef = *p.ProviderPaymentID
	}

	subtotalPaise := p.AmountPaise + p.DiscountPaise
	discountLabel := ""
	discountINR := ""
	if p.DiscountPaise > 0 {
		code := "COUPON"
		if p.CouponCode != nil && strings.TrimSpace(*p.CouponCode) != "" {
			code = strings.ToUpper(strings.TrimSpace(*p.CouponCode))
		}
		discountLabel = fmt.Sprintf("Discount (%s)", code)
		discountINR = "−" + formatINRPaise(p.DiscountPaise)
	}

	periodEnd := "—"
	if p.PlanExpiresAt != nil {
		periodEnd = p.PlanExpiresAt.UTC().Format("02 Jan 2006")
	}

	htmlBody, err := htmltemplate.Render("receipt.html", receiptTemplateData{
		DocTitle:       "Invoice",
		Badge:          "Paid",
		DocumentNumber: invNum,
		CustomerEmail:  customerEmail,
		DateLabel:      "Payment Date",
		DateFormatted:  p.PaidAt.UTC().Format("02 Jan 2006, 15:04 UTC"),
		PrimaryIDLabel: "Order ID",
		PrimaryIDValue: p.ID.String(),
		ReferenceLabel: fmt.Sprintf("Payment Reference (%s)", p.Provider),
		ReferenceValue: payRef,
		Currency:       p.Currency,
		ItemTitle:      fmt.Sprintf("BioLynq %s Plan", planName),
		ItemSubtitle:   fmt.Sprintf("%d month%s access", p.DurationMonths, plural(p.DurationMonths)),
		PeriodLabel:    fmt.Sprintf("%s – %s", p.PaidAt.UTC().Format("02 Jan 2006"), periodEnd),
		SubtotalINR:    formatINRPaise(subtotalPaise),
		DiscountLabel:  discountLabel,
		DiscountINR:    discountINR,
		TotalLabel:     "Total Paid",
		TotalINR:       formatINRPaise(p.AmountPaise),
		FooterNote:     "This is a computer-generated payment invoice issued by BioLynq.",
	})
	if err != nil {
		return "", "", err
	}
	return invNum, htmlBody, nil
}

// GetVoucherReceiptHTML renders a printable ₹0 voucher grant receipt for a redeemed voucher.
func (s *Service) GetVoucherReceiptHTML(ctx context.Context, userID, redemptionID uuid.UUID, customerEmail string) (string, string, error) {
	if s.coupons == nil {
		return "", "", shared.ErrNotFound
	}
	v, err := s.coupons.FindUserVoucherByID(ctx, redemptionID, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return "", "", shared.ErrNotFound
		}
		return "", "", err
	}

	planName := strings.ToUpper(v.GrantPlanSlug)
	if pl, err := s.plans.FindPlanBySlug(ctx, v.GrantPlanSlug); err == nil && strings.TrimSpace(pl.Name) != "" {
		planName = pl.Name
	}

	receiptNum := "VR-" + strings.ToUpper(v.ID.String()[:8])
	periodEnd := v.RedeemedAt.UTC().AddDate(0, v.GrantDurationMonths, 0)

	htmlBody, err := htmltemplate.Render("receipt.html", receiptTemplateData{
		DocTitle:       "Voucher Receipt",
		Badge:          "Voucher",
		DocumentNumber: receiptNum,
		CustomerEmail:  customerEmail,
		DateLabel:      "Redeemed Date",
		DateFormatted:  v.RedeemedAt.UTC().Format("02 Jan 2006, 15:04 UTC"),
		PrimaryIDLabel: "Redemption ID",
		PrimaryIDValue: v.ID.String(),
		ReferenceLabel: "Voucher Code",
		ReferenceValue: v.Code,
		Currency:       currencyINR,
		ItemTitle:      fmt.Sprintf("BioLynq %s Plan", planName),
		ItemSubtitle:   fmt.Sprintf("%d month%s promotional access", v.GrantDurationMonths, plural(v.GrantDurationMonths)),
		PeriodLabel:    fmt.Sprintf("%s – %s", v.RedeemedAt.UTC().Format("02 Jan 2006"), periodEnd.Format("02 Jan 2006")),
		SubtotalINR:    "₹0",
		DiscountLabel:  fmt.Sprintf("Voucher Credit (%s)", v.Code),
		DiscountINR:    "100% off",
		TotalLabel:     "Total Paid",
		TotalINR:       "₹0",
		FooterNote:     "This is a computer-generated ₹0 promotional voucher receipt issued by BioLynq.",
	})
	if err != nil {
		return "", "", err
	}
	return receiptNum, htmlBody, nil
}
