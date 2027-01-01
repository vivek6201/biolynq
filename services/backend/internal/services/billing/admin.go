package billing

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	paymentrepo "github.com/vivek6201/biolynq/internal/repository/payment"
	"github.com/vivek6201/biolynq/internal/shared"
)

// AdminPaymentItem is the enriched payment row returned to the admin console.
type AdminPaymentItem struct {
	PaymentSummary
	UserID    uuid.UUID `json:"user_id"`
	UserEmail string    `json:"user_email"`
}

// AdminPaymentsResponse wraps paginated admin payment listings with KPI stats.
type AdminPaymentsResponse struct {
	Items    []AdminPaymentItem            `json:"items"`
	Total    int64                         `json:"total"`
	Page     int                           `json:"page"`
	PageSize int                           `json:"page_size"`
	Stats    paymentrepo.AdminPaymentStats `json:"stats"`
}

// AdminListPayments returns filtered, paginated payments and revenue stats for admins.
func (s *Service) AdminListPayments(ctx context.Context, filter paymentrepo.AdminPaymentFilter) (*AdminPaymentsResponse, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 || filter.PageSize > 100 {
		filter.PageSize = 20
	}
	filter.Status = strings.ToLower(strings.TrimSpace(filter.Status))
	filter.Provider = strings.ToLower(strings.TrimSpace(filter.Provider))
	filter.Search = strings.TrimSpace(filter.Search)

	rows, total, err := s.payments.ListAdmin(ctx, filter)
	if err != nil {
		return nil, err
	}
	stats, err := s.payments.GetStats(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]AdminPaymentItem, 0, len(rows))
	for i := range rows {
		items = append(items, AdminPaymentItem{
			PaymentSummary: toPaymentSummary(&rows[i].Payment),
			UserID:         rows[i].UserID,
			UserEmail:      rows[i].UserEmail,
		})
	}
	return &AdminPaymentsResponse{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Stats:    stats,
	}, nil
}

// AdminReconcilePayment forces a live provider status check on a payment order.
func (s *Service) AdminReconcilePayment(ctx context.Context, paymentID uuid.UUID) (*AdminPaymentItem, error) {
	row, err := s.payments.FindByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	if row.Status == models.PaymentStatusPending && row.ProviderOrderID != nil {
		if _, err := s.reconcileOne(ctx, &row.Payment, time.Now().UTC()); err != nil {
			return nil, err
		}
		row, err = s.payments.FindByID(ctx, paymentID)
		if err != nil {
			return nil, err
		}
	}
	return &AdminPaymentItem{
		PaymentSummary: toPaymentSummary(&row.Payment),
		UserID:         row.UserID,
		UserEmail:      row.UserEmail,
	}, nil
}

// AdminMarkRefunded marks a payment as refunded and optionally reverts the user to Free.
func (s *Service) AdminMarkRefunded(ctx context.Context, paymentID uuid.UUID, reason string, revertToFree bool) (*PaymentSummary, error) {
	reason = strings.TrimSpace(reason)
	if len(reason) < 3 {
		return nil, fmt.Errorf("%w: refund reason is required (min 3 characters)", shared.ErrInvalidInput)
	}
	p, hashes, err := s.payments.MarkRefundedByID(ctx, paymentID, reason, revertToFree)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	if s.cache != nil {
		for _, h := range hashes {
			if h != "" {
				_ = s.cache.Delete(ctx, s.keys.Build("sess", "user", h))
			}
		}
	}
	summary := toPaymentSummary(p)
	return &summary, nil
}

// AdminGetInvoiceHTML returns the printable HTML invoice for any paid order.
func (s *Service) AdminGetInvoiceHTML(ctx context.Context, paymentID uuid.UUID) (string, string, error) {
	row, err := s.payments.FindByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return "", "", shared.ErrNotFound
		}
		return "", "", err
	}
	return s.GetInvoiceHTML(ctx, row.UserID, paymentID, row.UserEmail)
}
