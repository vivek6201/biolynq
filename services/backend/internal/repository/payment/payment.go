package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vivek6201/biolynq/internal/models"
	couponrepo "github.com/vivek6201/biolynq/internal/repository/coupon"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
)

// MarkPaidParams carries the verified settlement details applied atomically to a payment and user.
type MarkPaidParams struct {
	Provider            string
	ProviderOrderID     string
	ProviderPaymentID   string
	ProviderEventID     string
	AmountPaise         int
	Currency            string
	EnforceCouponLimits bool
	Now                 time.Time
}

// MarkPaidResult reports whether the payment transitioned from pending -> paid,
// along with the updated records and revoked session token hashes for cache invalidation.
type MarkPaidResult struct {
	Payment            *models.Payment
	UserEmail          string
	AlreadyPaid        bool
	RevokedTokenHashes []string
	PlanExpiresAt      time.Time
}

// AdminPaymentRow joins payment records with user email for admin moderation views.
type AdminPaymentRow struct {
	models.Payment
	UserEmail string `json:"user_email"`
}

// AdminPaymentFilter specifies filtering and pagination for admin payment listings.
type AdminPaymentFilter struct {
	Status   string
	Provider string
	Search   string
	Page     int
	PageSize int
}

// AdminPaymentStats holds platform-wide payment KPI aggregates.
type AdminPaymentStats struct {
	TotalRevenuePaise int64 `json:"total_revenue_paise"`
	PaidCount         int64 `json:"paid_count"`
	PendingCount      int64 `json:"pending_count"`
	FailedCount       int64 `json:"failed_count"`
	RefundedCount     int64 `json:"refunded_count"`
}

// Repository defines persistence operations for plan payments.
type Repository interface {
	Create(ctx context.Context, p *models.Payment) error
	UpdateProviderOrder(ctx context.Context, id uuid.UUID, provider, providerOrderID string) error
	FindByID(ctx context.Context, id uuid.UUID) (*AdminPaymentRow, error)
	FindByIDAndUser(ctx context.Context, id, userID uuid.UUID) (*models.Payment, error)
	FindByProviderOrder(ctx context.Context, provider, providerOrderID string) (*models.Payment, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit int) ([]models.Payment, error)
	ListAdmin(ctx context.Context, filter AdminPaymentFilter) ([]AdminPaymentRow, int64, error)
	GetStats(ctx context.Context) (AdminPaymentStats, error)
	ListPendingBefore(ctx context.Context, createdBefore, createdAfter time.Time, limit int) ([]models.Payment, error)
	MarkPaidAndUpgrade(ctx context.Context, params MarkPaidParams) (*MarkPaidResult, error)
	MarkStatus(ctx context.Context, provider, providerOrderID string, status models.PaymentStatus, paymentID, eventID, failureReason string) (*models.Payment, error)
	MarkRefundedByID(ctx context.Context, id uuid.UUID, reason string, revertToFree bool) (*models.Payment, []string, error)
	MarkFailedByID(ctx context.Context, id uuid.UUID, failureReason string) error
}

type gormRepository struct {
	db *gorm.DB
}

// NewRepository constructs a GORM-backed payment Repository.
func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func translateErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dberr.ErrNotFound
	}
	return dberr.MapPGError(err)
}

func (r *gormRepository) Create(ctx context.Context, p *models.Payment) error {
	return translateErr(r.db.WithContext(ctx).Create(p).Error)
}

func (r *gormRepository) UpdateProviderOrder(ctx context.Context, id uuid.UUID, provider, providerOrderID string) error {
	res := r.db.WithContext(ctx).
		Model(&models.Payment{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"provider":          provider,
			"provider_order_id": providerOrderID,
		})
	if res.Error != nil {
		return translateErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (r *gormRepository) FindByIDAndUser(ctx context.Context, id, userID uuid.UUID) (*models.Payment, error) {
	var p models.Payment
	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&p).Error
	if err != nil {
		return nil, translateErr(err)
	}
	return &p, nil
}

func (r *gormRepository) FindByProviderOrder(ctx context.Context, provider, providerOrderID string) (*models.Payment, error) {
	var p models.Payment
	err := r.db.WithContext(ctx).
		Where("provider = ? AND provider_order_id = ?", provider, providerOrderID).
		First(&p).Error
	if err != nil {
		return nil, translateErr(err)
	}
	return &p, nil
}

func (r *gormRepository) ListByUser(ctx context.Context, userID uuid.UUID, limit int) ([]models.Payment, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	var out []models.Payment
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&out).Error
	if err != nil {
		return nil, translateErr(err)
	}
	return out, nil
}

func (r *gormRepository) ListPendingBefore(ctx context.Context, createdBefore, createdAfter time.Time, limit int) ([]models.Payment, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var out []models.Payment
	err := r.db.WithContext(ctx).
		Where("status = ? AND provider_order_id IS NOT NULL AND created_at <= ? AND created_at >= ?",
			models.PaymentStatusPending, createdBefore, createdAfter).
		Order("created_at ASC").
		Limit(limit).
		Find(&out).Error
	if err != nil {
		return nil, translateErr(err)
	}
	return out, nil
}

// ErrAmountMismatch is returned when a provider event's amount or currency does not match the DB order.
var ErrAmountMismatch = errors.New("payment amount or currency mismatch")

// MarkPaidAndUpgrade atomically locks the payment row, verifies amount/currency, marks it paid
// (idempotently), extends users.plan_expires_at (stacking if already on the same active plan),
// and collects active session token hashes so Redis can be refreshed immediately.
func (r *gormRepository) MarkPaidAndUpgrade(ctx context.Context, params MarkPaidParams) (*MarkPaidResult, error) {
	now := params.Now.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}

	var result MarkPaidResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p models.Payment
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("provider = ? AND provider_order_id = ?", params.Provider, params.ProviderOrderID).
			First(&p).Error; err != nil {
			return translateErr(err)
		}

		// Strict idempotency: duplicate webhooks or refunded orders are terminal no-ops.
		if p.Status == models.PaymentStatusPaid || p.Status == models.PaymentStatusRefunded {
			result = MarkPaidResult{
				Payment:     &p,
				AlreadyPaid: true,
			}
			if p.PlanExpiresAt != nil {
				result.PlanExpiresAt = *p.PlanExpiresAt
			}
			return nil
		}

		if params.AmountPaise != p.AmountPaise || (params.Currency != "" && params.Currency != p.Currency) {
			return ErrAmountMismatch
		}

		// Lock and (when enforcing limits, e.g. 100%-off coupons) re-verify coupon eligibility
		// atomically inside the transaction before mutating payment/user state.
		var lockedCoupon *models.Coupon
		if p.CouponCode != nil && *p.CouponCode != "" {
			var c models.Coupon
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("UPPER(code) = UPPER(?)", *p.CouponCode).
				First(&c).Error
			if err != nil {
				if params.EnforceCouponLimits {
					return translateErr(err)
				}
			} else {
				if params.EnforceCouponLimits {
					if !c.IsActive {
						return couponrepo.ErrCouponInactive
					}
					if c.StartsAt != nil && now.Before(c.StartsAt.UTC()) {
						return couponrepo.ErrCouponNotStarted
					}
					if c.ExpiresAt != nil && !now.Before(c.ExpiresAt.UTC()) {
						return couponrepo.ErrCouponExpired
					}
					if c.MaxRedemptions != nil && c.UsedCount >= *c.MaxRedemptions {
						return couponrepo.ErrCouponExhausted
					}
					var userUses int64
					if err := tx.Model(&models.CouponRedemption{}).
						Where("coupon_id = ? AND user_id = ?", c.ID, p.UserID).
						Count(&userUses).Error; err != nil {
						return translateErr(err)
					}
					if c.PerUserLimit > 0 && int(userUses) >= c.PerUserLimit {
						return couponrepo.ErrCouponUserLimit
					}
					if c.FirstPurchaseOnly {
						var paidOrders int64
						if err := tx.Model(&models.Payment{}).
							Where("user_id = ? AND status = ?", p.UserID, models.PaymentStatusPaid).
							Count(&paidOrders).Error; err != nil {
							return translateErr(err)
						}
						if paidOrders > 0 {
							return couponrepo.ErrCouponFirstOrderOnly
						}
					}
				}
				lockedCoupon = &c
			}
		}

		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", p.UserID).
			First(&u).Error; err != nil {
			return translateErr(err)
		}

		// Stack duration when renewing the same active paid plan; otherwise start from now.
		base := now
		if u.EffectivePlan() == p.PlanSlug && u.PlanExpiresAt != nil && u.PlanExpiresAt.After(now) {
			base = u.PlanExpiresAt.UTC()
		}
		expiresAt := base.AddDate(0, p.DurationMonths, 0)

		var payIDPtr, evIDPtr *string
		if params.ProviderPaymentID != "" {
			v := params.ProviderPaymentID
			payIDPtr = &v
		}
		if params.ProviderEventID != "" {
			v := params.ProviderEventID
			evIDPtr = &v
		}

		// Allocate a sequential invoice number only when transitioning pending -> paid.
		invoicePtr := p.InvoiceNumber
		if invoicePtr == nil || *invoicePtr == "" {
			var seq int64
			if err := tx.Raw(`SELECT nextval('payment_invoice_seq')`).Scan(&seq).Error; err != nil {
				return translateErr(err)
			}
			inv := fmt.Sprintf("BL-%d-%05d", now.Year(), seq)
			invoicePtr = &inv
		}

		if err := tx.Model(&models.Payment{}).
			Where("id = ?", p.ID).
			Updates(map[string]any{
				"status":              models.PaymentStatusPaid,
				"provider_payment_id": payIDPtr,
				"provider_event_id":   evIDPtr,
				"invoice_number":      invoicePtr,
				"failure_reason":      "",
				"paid_at":             now,
				"plan_expires_at":     expiresAt,
			}).Error; err != nil {
			return translateErr(err)
		}

		if err := tx.Model(&models.User{}).
			Where("id = ?", u.ID).
			Updates(map[string]any{
				"plan":            p.PlanSlug,
				"plan_expires_at": expiresAt,
			}).Error; err != nil {
			return translateErr(err)
		}

		// Record coupon redemption and increment used_count atomically.
		if lockedCoupon != nil {
			pid := p.ID
			if err := tx.Create(&models.CouponRedemption{
				CouponID:      lockedCoupon.ID,
				UserID:        u.ID,
				PaymentID:     &pid,
				DiscountPaise: p.DiscountPaise,
				RedeemedAt:    now,
			}).Error; err != nil {
				return translateErr(err)
			}
			if err := tx.Model(&models.Coupon{}).
				Where("id = ?", lockedCoupon.ID).
				Update("used_count", gorm.Expr("used_count + 1")).Error; err != nil {
				return translateErr(err)
			}
		}

		var hashes []string
		if err := tx.Model(&models.Session{}).
			Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", u.ID, now).
			Pluck("token_hash", &hashes).Error; err != nil {
			return translateErr(err)
		}

		p.Status = models.PaymentStatusPaid
		p.ProviderPaymentID = payIDPtr
		p.ProviderEventID = evIDPtr
		p.InvoiceNumber = invoicePtr
		p.FailureReason = ""
		p.PaidAt = &now
		p.PlanExpiresAt = &expiresAt

		result = MarkPaidResult{
			Payment:            &p,
			UserEmail:          u.Email,
			AlreadyPaid:        false,
			RevokedTokenHashes: hashes,
			PlanExpiresAt:      expiresAt,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// MarkStatus updates a non-paid payment to failed, refunded, or expired idempotently.
func (r *gormRepository) MarkStatus(ctx context.Context, provider, providerOrderID string, status models.PaymentStatus, paymentID, eventID, failureReason string) (*models.Payment, error) {
	var out models.Payment
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("provider = ? AND provider_order_id = ?", provider, providerOrderID).
			First(&out).Error; err != nil {
			return translateErr(err)
		}
		// Never downgrade a paid order to failed or expired.
		if out.Status == models.PaymentStatusPaid && (status == models.PaymentStatusFailed || status == models.PaymentStatusExpired) {
			return nil
		}
		updates := map[string]any{
			"status": status,
		}
		if paymentID != "" {
			updates["provider_payment_id"] = paymentID
		}
		if eventID != "" {
			updates["provider_event_id"] = eventID
		}
		if failureReason != "" {
			if len(failureReason) > 300 {
				failureReason = failureReason[:300]
			}
			updates["failure_reason"] = failureReason
		}
		if err := tx.Model(&models.Payment{}).Where("id = ?", out.ID).Updates(updates).Error; err != nil {
			return translateErr(err)
		}
		out.Status = status
		if failureReason != "" {
			out.FailureReason = failureReason
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// MarkFailedByID marks a payment row failed when provider checkout creation errors before an order ID exists.
func (r *gormRepository) MarkFailedByID(ctx context.Context, id uuid.UUID, failureReason string) error {
	if len(failureReason) > 300 {
		failureReason = failureReason[:300]
	}
	return translateErr(r.db.WithContext(ctx).
		Model(&models.Payment{}).
		Where("id = ? AND status = ?", id, models.PaymentStatusPending).
		Updates(map[string]any{
			"status":         models.PaymentStatusFailed,
			"failure_reason": failureReason,
		}).Error)
}

func (r *gormRepository) FindByID(ctx context.Context, id uuid.UUID) (*AdminPaymentRow, error) {
	var row AdminPaymentRow
	err := r.db.WithContext(ctx).
		Table("payments p").
		Select("p.*, u.email AS user_email").
		Joins("LEFT JOIN users u ON u.id = p.user_id").
		Where("p.id = ?", id).
		Scan(&row).Error
	if err != nil {
		return nil, translateErr(err)
	}
	if row.ID == uuid.Nil {
		return nil, dberr.ErrNotFound
	}
	return &row, nil
}

func (r *gormRepository) ListAdmin(ctx context.Context, filter AdminPaymentFilter) ([]AdminPaymentRow, int64, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	q := r.db.WithContext(ctx).
		Table("payments p").
		Joins("LEFT JOIN users u ON u.id = p.user_id")

	if filter.Status != "" && filter.Status != "all" {
		q = q.Where("p.status = ?", filter.Status)
	}
	if filter.Provider != "" && filter.Provider != "all" {
		q = q.Where("p.provider = ?", filter.Provider)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		q = q.Where(
			"(LOWER(u.email) LIKE LOWER(?) OR LOWER(COALESCE(p.invoice_number, '')) LIKE LOWER(?) OR LOWER(COALESCE(p.provider_order_id, '')) LIKE LOWER(?) OR LOWER(COALESCE(p.provider_payment_id, '')) LIKE LOWER(?) OR CAST(p.id AS text) LIKE ?)",
			like, like, like, like, like,
		)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translateErr(err)
	}

	var rows []AdminPaymentRow
	err := q.Select("p.*, u.email AS user_email").
		Order("p.created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, translateErr(err)
	}
	if rows == nil {
		rows = []AdminPaymentRow{}
	}
	return rows, total, nil
}

func (r *gormRepository) GetStats(ctx context.Context) (AdminPaymentStats, error) {
	var stats AdminPaymentStats
	err := r.db.WithContext(ctx).
		Table("payments").
		Select(`
			COALESCE(SUM(CASE WHEN status = 'paid' THEN amount_paise ELSE 0 END), 0) AS total_revenue_paise,
			COALESCE(SUM(CASE WHEN status = 'paid' THEN 1 ELSE 0 END), 0) AS paid_count,
			COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0) AS pending_count,
			COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0) AS failed_count,
			COALESCE(SUM(CASE WHEN status = 'refunded' THEN 1 ELSE 0 END), 0) AS refunded_count
		`).
		Scan(&stats).Error
	if err != nil {
		return AdminPaymentStats{}, translateErr(err)
	}
	return stats, nil
}

// MarkRefundedByID marks a paid payment as refunded with an audit reason and optionally
// reverts the user back to the default free plan (clearing plan_expires_at).
func (r *gormRepository) MarkRefundedByID(ctx context.Context, id uuid.UUID, reason string, revertToFree bool) (*models.Payment, []string, error) {
	if len(reason) > 300 {
		reason = reason[:300]
	}
	var p models.Payment
	var hashes []string
	now := time.Now().UTC()

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", id).
			First(&p).Error; err != nil {
			return translateErr(err)
		}
		if err := tx.Model(&models.Payment{}).
			Where("id = ?", p.ID).
			Updates(map[string]any{
				"status":         models.PaymentStatusRefunded,
				"failure_reason": reason,
			}).Error; err != nil {
			return translateErr(err)
		}
		p.Status = models.PaymentStatusRefunded
		p.FailureReason = reason

		if revertToFree {
			if err := tx.Model(&models.User{}).
				Where("id = ?", p.UserID).
				Updates(map[string]any{
					"plan":            models.UserPlanFree,
					"plan_expires_at": nil,
				}).Error; err != nil {
				return translateErr(err)
			}
			if err := tx.Model(&models.Session{}).
				Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", p.UserID, now).
				Pluck("token_hash", &hashes).Error; err != nil {
				return translateErr(err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return &p, hashes, nil
}
