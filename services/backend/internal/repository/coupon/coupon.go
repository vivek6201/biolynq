package coupon

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
)

// ListFilter filters admin coupon listings.
type ListFilter struct {
	Kind     string
	Status   string // "all", "active", "paused", "expired"
	Search   string
	Page     int
	PageSize int
}

// RedemptionRow joins a coupon redemption with user email for admin auditing.
type RedemptionRow struct {
	models.CouponRedemption
	UserEmail string `json:"user_email"`
}

// UserVoucherRow joins a creator's voucher redemption with coupon metadata.
type UserVoucherRow struct {
	ID                  uuid.UUID `json:"id"`
	Code                string    `json:"code"`
	GrantPlanSlug       string    `json:"grant_plan_slug"`
	GrantDurationMonths int       `json:"grant_duration_months"`
	RedeemedAt          time.Time `json:"redeemed_at"`
}

// RedeemVoucherResult returns the updated user plan details and evicted session hashes.
type RedeemVoucherResult struct {
	Coupon             *models.Coupon
	PlanSlug           string
	PlanExpiresAt      time.Time
	RevokedTokenHashes []string
	UserEmail          string
}

// Sentinel validation errors returned inside transactional redemption checks.
var (
	ErrCouponInactive       = errors.New("coupon is paused or inactive")
	ErrCouponNotStarted     = errors.New("coupon is not active yet")
	ErrCouponExpired        = errors.New("coupon has expired")
	ErrCouponExhausted      = errors.New("coupon redemption limit has been reached")
	ErrCouponUserLimit      = errors.New("you have already used this coupon")
	ErrCouponFirstOrderOnly = errors.New("coupon is valid for first-time purchases only")
	ErrCouponWrongKind      = errors.New("invalid code type for this action")
	ErrPlanDowngradeBlocked = errors.New("your current plan is already higher than or equal to this voucher")
)

// Repository defines persistence operations for coupons, vouchers, and redemptions.
type Repository interface {
	FindByCode(ctx context.Context, code string) (*models.Coupon, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Coupon, error)
	List(ctx context.Context, filter ListFilter) ([]models.Coupon, int64, error)
	ListRedemptions(ctx context.Context, couponID uuid.UUID, limit int) ([]RedemptionRow, error)
	ListUserVouchers(ctx context.Context, userID uuid.UUID, limit int) ([]UserVoucherRow, error)
	FindUserVoucherByID(ctx context.Context, redemptionID, userID uuid.UUID) (*UserVoucherRow, error)
	CountUserRedemptions(ctx context.Context, couponID, userID uuid.UUID) (int64, error)
	CountUserPaidOrders(ctx context.Context, userID uuid.UUID) (int64, error)
	Create(ctx context.Context, c *models.Coupon) error
	Update(ctx context.Context, c *models.Coupon) error
	SetActive(ctx context.Context, id uuid.UUID, active bool) (*models.Coupon, error)
	RedeemDirectTx(ctx context.Context, code string, userID uuid.UUID, now time.Time, planTierCheck func(currentPlan, grantPlan string) error) (*RedeemVoucherResult, error)
}

type gormRepository struct {
	db *gorm.DB
}

// NewRepository constructs a GORM-backed coupon Repository.
func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func translateErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dberr.ErrNotFound
	}
	return dberr.MapPGError(err)
}

func (r *gormRepository) FindByCode(ctx context.Context, code string) (*models.Coupon, error) {
	var c models.Coupon
	err := r.db.WithContext(ctx).
		Where("UPPER(code) = UPPER(?)", strings.TrimSpace(code)).
		First(&c).Error
	if err != nil {
		return nil, translateErr(err)
	}
	return &c, nil
}

func (r *gormRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Coupon, error) {
	var c models.Coupon
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&c).Error
	if err != nil {
		return nil, translateErr(err)
	}
	return &c, nil
}

func (r *gormRepository) List(ctx context.Context, filter ListFilter) ([]models.Coupon, int64, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	q := r.db.WithContext(ctx).Model(&models.Coupon{})
	if filter.Kind != "" && filter.Kind != "all" {
		q = q.Where("kind = ?", filter.Kind)
	}
	now := time.Now().UTC()
	switch filter.Status {
	case "active":
		q = q.Where("is_active = true AND (expires_at IS NULL OR expires_at > ?)", now)
	case "paused":
		q = q.Where("is_active = false")
	case "expired":
		q = q.Where("expires_at IS NOT NULL AND expires_at <= ?", now)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		q = q.Where("(LOWER(code) LIKE LOWER(?) OR LOWER(description) LIKE LOWER(?))", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translateErr(err)
	}

	var rows []models.Coupon
	err := q.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error
	if err != nil {
		return nil, 0, translateErr(err)
	}
	if rows == nil {
		rows = []models.Coupon{}
	}
	return rows, total, nil
}

func (r *gormRepository) ListRedemptions(ctx context.Context, couponID uuid.UUID, limit int) ([]RedemptionRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows []RedemptionRow
	err := r.db.WithContext(ctx).
		Table("coupon_redemptions cr").
		Select("cr.*, u.email AS user_email").
		Joins("LEFT JOIN users u ON u.id = cr.user_id").
		Where("cr.coupon_id = ?", couponID).
		Order("cr.redeemed_at DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, translateErr(err)
	}
	if rows == nil {
		rows = []RedemptionRow{}
	}
	return rows, nil
}

func (r *gormRepository) ListUserVouchers(ctx context.Context, userID uuid.UUID, limit int) ([]UserVoucherRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	var rows []UserVoucherRow
	err := r.db.WithContext(ctx).
		Table("coupon_redemptions cr").
		Select("cr.id, c.code, COALESCE(c.grant_plan_slug, '') AS grant_plan_slug, COALESCE(c.grant_duration_months, 0) AS grant_duration_months, cr.redeemed_at").
		Joins("JOIN coupons c ON c.id = cr.coupon_id").
		Where("cr.user_id = ? AND c.kind = ?", userID, models.CouponKindVoucher).
		Order("cr.redeemed_at DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, translateErr(err)
	}
	if rows == nil {
		rows = []UserVoucherRow{}
	}
	return rows, nil
}

func (r *gormRepository) FindUserVoucherByID(ctx context.Context, redemptionID, userID uuid.UUID) (*UserVoucherRow, error) {
	var row UserVoucherRow
	err := r.db.WithContext(ctx).
		Table("coupon_redemptions cr").
		Select("cr.id, c.code, COALESCE(c.grant_plan_slug, '') AS grant_plan_slug, COALESCE(c.grant_duration_months, 0) AS grant_duration_months, cr.redeemed_at").
		Joins("JOIN coupons c ON c.id = cr.coupon_id").
		Where("cr.id = ? AND cr.user_id = ? AND c.kind = ?", redemptionID, userID, models.CouponKindVoucher).
		Scan(&row).Error
	if err != nil {
		return nil, translateErr(err)
	}
	if row.ID == uuid.Nil {
		return nil, dberr.ErrNotFound
	}
	return &row, nil
}

func (r *gormRepository) CountUserRedemptions(ctx context.Context, couponID, userID uuid.UUID) (int64, error) {
	var cnt int64
	err := r.db.WithContext(ctx).
		Model(&models.CouponRedemption{}).
		Where("coupon_id = ? AND user_id = ?", couponID, userID).
		Count(&cnt).Error
	return cnt, translateErr(err)
}

func (r *gormRepository) CountUserPaidOrders(ctx context.Context, userID uuid.UUID) (int64, error) {
	var cnt int64
	err := r.db.WithContext(ctx).
		Model(&models.Payment{}).
		Where("user_id = ? AND status = ?", userID, models.PaymentStatusPaid).
		Count(&cnt).Error
	return cnt, translateErr(err)
}

func (r *gormRepository) Create(ctx context.Context, c *models.Coupon) error {
	return translateErr(r.db.WithContext(ctx).Create(c).Error)
}

func (r *gormRepository) Update(ctx context.Context, c *models.Coupon) error {
	return translateErr(r.db.WithContext(ctx).Save(c).Error)
}

func (r *gormRepository) SetActive(ctx context.Context, id uuid.UUID, active bool) (*models.Coupon, error) {
	var c models.Coupon
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&c).Error; err != nil {
			return translateErr(err)
		}
		if err := tx.Model(&models.Coupon{}).Where("id = ?", c.ID).Update("is_active", active).Error; err != nil {
			return translateErr(err)
		}
		c.IsActive = active
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// RedeemDirectTx atomically locks the coupon and user rows, validates all limits
// (active, window, max_redemptions, per_user_limit, first_purchase_only, no downgrade),
// stacks plan_expires_at, records the redemption, and increments used_count.
func (r *gormRepository) RedeemDirectTx(
	ctx context.Context,
	code string,
	userID uuid.UUID,
	now time.Time,
	planTierCheck func(currentPlan, grantPlan string) error,
) (*RedeemVoucherResult, error) {
	now = now.UTC()
	var result RedeemVoucherResult

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var c models.Coupon
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("UPPER(code) = UPPER(?)", strings.TrimSpace(code)).
			First(&c).Error; err != nil {
			return translateErr(err)
		}
		if c.Kind != models.CouponKindVoucher || c.GrantPlanSlug == nil || c.GrantDurationMonths == nil || *c.GrantDurationMonths <= 0 {
			return ErrCouponWrongKind
		}
		if !c.IsActive {
			return ErrCouponInactive
		}
		if c.StartsAt != nil && now.Before(c.StartsAt.UTC()) {
			return ErrCouponNotStarted
		}
		if c.ExpiresAt != nil && !now.Before(c.ExpiresAt.UTC()) {
			return ErrCouponExpired
		}
		if c.MaxRedemptions != nil && c.UsedCount >= *c.MaxRedemptions {
			return ErrCouponExhausted
		}

		var userUses int64
		if err := tx.Model(&models.CouponRedemption{}).
			Where("coupon_id = ? AND user_id = ?", c.ID, userID).
			Count(&userUses).Error; err != nil {
			return translateErr(err)
		}
		if c.PerUserLimit > 0 && int(userUses) >= c.PerUserLimit {
			return ErrCouponUserLimit
		}

		if c.FirstPurchaseOnly {
			var paidOrders int64
			if err := tx.Model(&models.Payment{}).
				Where("user_id = ? AND status = ?", userID, models.PaymentStatusPaid).
				Count(&paidOrders).Error; err != nil {
				return translateErr(err)
			}
			if paidOrders > 0 {
				return ErrCouponFirstOrderOnly
			}
		}

		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", userID).
			First(&u).Error; err != nil {
			return translateErr(err)
		}

		grantSlug := strings.ToLower(strings.TrimSpace(*c.GrantPlanSlug))
		if planTierCheck != nil {
			if err := planTierCheck(u.EffectivePlan(), grantSlug); err != nil {
				return err
			}
		}

		base := now
		if u.EffectivePlan() == grantSlug && u.PlanExpiresAt != nil && u.PlanExpiresAt.After(now) {
			base = u.PlanExpiresAt.UTC()
		}
		expiresAt := base.AddDate(0, *c.GrantDurationMonths, 0)

		if err := tx.Model(&models.User{}).
			Where("id = ?", u.ID).
			Updates(map[string]any{
				"plan":            grantSlug,
				"plan_expires_at": expiresAt,
			}).Error; err != nil {
			return translateErr(err)
		}

		redemption := &models.CouponRedemption{
			CouponID:      c.ID,
			UserID:        u.ID,
			DiscountPaise: 0,
			RedeemedAt:    now,
		}
		if err := tx.Create(redemption).Error; err != nil {
			return translateErr(err)
		}
		if err := tx.Model(&models.Coupon{}).
			Where("id = ?", c.ID).
			Update("used_count", gorm.Expr("used_count + 1")).Error; err != nil {
			return translateErr(err)
		}
		c.UsedCount++

		var hashes []string
		if err := tx.Model(&models.Session{}).
			Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", u.ID, now).
			Pluck("token_hash", &hashes).Error; err != nil {
			return translateErr(err)
		}

		result = RedeemVoucherResult{
			Coupon:             &c,
			PlanSlug:           grantSlug,
			PlanExpiresAt:      expiresAt,
			RevokedTokenHashes: hashes,
			UserEmail:          u.Email,
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("redeem voucher: %w", err)
	}
	return &result, nil
}
