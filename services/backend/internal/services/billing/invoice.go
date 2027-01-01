package billing

import (
	"context"
	"errors"
	"fmt"
	stdhtml "html"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
)

// ErrInvoiceNotReady is returned when requesting an invoice for an unpaid payment.
var ErrInvoiceNotReady = errors.New("invoice is only available for paid orders")

// InvoiceData holds the normalized printable invoice details for a paid order.
type InvoiceData struct {
	InvoiceNumber     string
	OrderID           string
	Provider          string
	ProviderPaymentID string
	CustomerEmail     string
	PlanName          string
	DurationMonths    int
	AmountINR         string
	Currency          string
	PaidAt            time.Time
	PeriodStart       time.Time
	PeriodEnd         *time.Time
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

	rupees := float64(p.AmountPaise) / 100.0
	amountStr := fmt.Sprintf("₹%.0f", rupees)
	if p.AmountPaise%100 != 0 {
		amountStr = fmt.Sprintf("₹%.2f", rupees)
	}

	data := InvoiceData{
		InvoiceNumber:     invNum,
		OrderID:           p.ID.String(),
		Provider:          p.Provider,
		ProviderPaymentID: payRef,
		CustomerEmail:     customerEmail,
		PlanName:          planName,
		DurationMonths:    p.DurationMonths,
		AmountINR:         amountStr,
		Currency:          p.Currency,
		PaidAt:            p.PaidAt.UTC(),
		PeriodStart:       p.PaidAt.UTC(),
		PeriodEnd:         p.PlanExpiresAt,
	}

	return invNum, renderInvoiceHTML(data), nil
}

func renderInvoiceHTML(d InvoiceData) string {
	esc := stdhtml.EscapeString
	periodEnd := "—"
	if d.PeriodEnd != nil {
		periodEnd = d.PeriodEnd.UTC().Format("02 Jan 2006")
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Invoice %s — BioLynq</title>
  <style>
    :root { color-scheme: light; }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      padding: 32px 16px;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Inter, Roboto, sans-serif;
      background: #f4f4f5;
      color: #18181b;
    }
    .sheet {
      max-width: 720px;
      margin: 0 auto;
      background: #fff;
      border: 1px solid #e4e4e7;
      border-radius: 16px;
      padding: 40px;
    }
    .top {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      gap: 24px;
      border-bottom: 1px solid #e4e4e7;
      padding-bottom: 24px;
    }
    .brand { font-size: 22px; font-weight: 800; letter-spacing: -0.02em; }
    .sub { font-size: 12px; color: #71717a; margin-top: 4px; }
    .badge {
      display: inline-block;
      background: #dcfce7;
      color: #166534;
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.06em;
      padding: 4px 10px;
      border-radius: 999px;
      text-transform: uppercase;
    }
    .meta {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 16px 24px;
      margin: 24px 0;
      font-size: 13px;
    }
    .label { font-size: 11px; text-transform: uppercase; letter-spacing: 0.05em; color: #71717a; margin-bottom: 4px; }
    .mono { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; }
    table { width: 100%%; border-collapse: collapse; margin-top: 16px; font-size: 13px; }
    th {
      text-align: left;
      font-size: 11px;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: #71717a;
      border-bottom: 1px solid #e4e4e7;
      padding: 10px 0;
    }
    td { padding: 14px 0; border-bottom: 1px solid #f4f4f5; vertical-align: top; }
    .right { text-align: right; }
    .total-row td { border-bottom: none; font-size: 15px; font-weight: 700; padding-top: 18px; }
    .actions {
      max-width: 720px;
      margin: 16px auto 0;
      display: flex;
      justify-content: flex-end;
    }
    .btn {
      background: #18181b;
      color: #fff;
      border: 0;
      border-radius: 999px;
      padding: 10px 18px;
      font-size: 13px;
      font-weight: 600;
      cursor: pointer;
    }
    .footer {
      margin-top: 32px;
      padding-top: 16px;
      border-top: 1px solid #e4e4e7;
      font-size: 12px;
      color: #71717a;
      line-height: 1.5;
    }
    @media print {
      body { background: #fff; padding: 0; }
      .sheet { border: none; border-radius: 0; padding: 0; }
      .actions { display: none; }
    }
  </style>
</head>
<body>
  <div class="sheet">
    <div class="top">
      <div>
        <div class="brand">BioLynq</div>
        <div class="sub">biolynq.in · India (INR)</div>
      </div>
      <div class="right">
        <div class="badge">Paid</div>
        <div class="sub mono" style="margin-top:8px;">%s</div>
      </div>
    </div>

    <div class="meta">
      <div>
        <div class="label">Billed To</div>
        <div>%s</div>
      </div>
      <div>
        <div class="label">Payment Date</div>
        <div>%s</div>
      </div>
      <div>
        <div class="label">Order ID</div>
        <div class="mono">%s</div>
      </div>
      <div>
        <div class="label">Payment Reference (%s)</div>
        <div class="mono">%s</div>
      </div>
    </div>

    <table>
      <thead>
        <tr>
          <th>Description</th>
          <th>Billing Period</th>
          <th class="right">Amount (%s)</th>
        </tr>
      </thead>
      <tbody>
        <tr>
          <td>
            <strong>BioLynq %s Plan</strong>
            <div class="sub">%d month%s access</div>
          </td>
          <td>%s – %s</td>
          <td class="right">%s</td>
        </tr>
        <tr class="total-row">
          <td colspan="2">Total Paid</td>
          <td class="right">%s</td>
        </tr>
      </tbody>
    </table>

    <div class="footer">
      This is a computer-generated payment receipt / invoice issued by BioLynq.
      For billing questions, reach out to support@biolynq.in quoting invoice <strong>%s</strong>.
    </div>
  </div>

  <div class="actions">
    <button class="btn" onclick="window.print()">Print / Save PDF</button>
  </div>
</body>
</html>`,
		esc(d.InvoiceNumber),
		esc(d.InvoiceNumber),
		esc(d.CustomerEmail),
		esc(d.PaidAt.Format("02 Jan 2006, 15:04 UTC")),
		esc(d.OrderID),
		esc(d.Provider),
		esc(d.ProviderPaymentID),
		esc(d.Currency),
		esc(d.PlanName),
		d.DurationMonths,
		plural(d.DurationMonths),
		esc(d.PeriodStart.Format("02 Jan 2006")),
		esc(periodEnd),
		esc(d.AmountINR),
		esc(d.AmountINR),
		esc(d.InvoiceNumber),
	)
}
