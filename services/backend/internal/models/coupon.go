package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CouponKind distinguishes checkout discount coupons from direct plan-grant vouchers.
type CouponKind string

const (
	CouponKindDiscount CouponKind = "discount"
	CouponKindVoucher  CouponKind = "voucher"
)

// DiscountType specifies whether a discount coupon reduces the price by percentage or fixed INR.
type DiscountType string

const (
	DiscountTypePercent  DiscountType = "percent"
	DiscountTypeFixedINR DiscountType = "fixed_inr"
)

// Coupon stores both promo discount coupons and direct free-plan voucher codes.
type Coupon struct {
	ID                  uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Code                string         `gorm:"type:varchar(40);uniqueIndex;not null" json:"code"`
	Description         string         `gorm:"type:varchar(300);not null;default:''" json:"description"`
	Kind                CouponKind     `gorm:"type:varchar(16);not null;index" json:"kind"`
	DiscountType        *DiscountType  `gorm:"type:varchar(16)" json:"discount_type,omitempty"`
	DiscountValue       int            `gorm:"not null;default:0" json:"discount_value"`
	MaxDiscountINR      *int           `gorm:"type:integer" json:"max_discount_inr,omitempty"`
	MinOrderINR         int            `gorm:"not null;default:0" json:"min_order_inr"`
	GrantPlanSlug       *string        `gorm:"type:varchar(64)" json:"grant_plan_slug,omitempty"`
	GrantDurationMonths *int           `gorm:"type:integer" json:"grant_duration_months,omitempty"`
	ApplicablePlans     json.RawMessage `gorm:"type:jsonb;not null;default:'[]'" json:"applicable_plans"`
	ApplicableDurations json.RawMessage `gorm:"type:jsonb;not null;default:'[]'" json:"applicable_durations"`
	MaxRedemptions      *int           `gorm:"type:integer" json:"max_redemptions,omitempty"`
	UsedCount           int            `gorm:"not null;default:0" json:"used_count"`
	PerUserLimit        int            `gorm:"not null;default:1" json:"per_user_limit"`
	FirstPurchaseOnly   bool           `gorm:"not null;default:false" json:"first_purchase_only"`
	StartsAt            *time.Time     `gorm:"type:timestamptz" json:"starts_at,omitempty"`
	ExpiresAt           *time.Time     `gorm:"type:timestamptz" json:"expires_at,omitempty"`
	IsActive            bool           `gorm:"not null;default:true;index" json:"is_active"`
	CreatedAt           time.Time      `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt           time.Time      `gorm:"type:timestamptz;not null" json:"updated_at"`
}

// CouponRedemption is an immutable record of a single coupon or voucher use.
type CouponRedemption struct {
	ID            uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CouponID      uuid.UUID  `gorm:"type:uuid;not null;index:idx_coupon_redemptions_coupon_user,priority:1" json:"coupon_id"`
	UserID        uuid.UUID  `gorm:"type:uuid;not null;index:idx_coupon_redemptions_coupon_user,priority:2;index:idx_coupon_redemptions_user_redeemed,priority:1" json:"user_id"`
	PaymentID     *uuid.UUID `gorm:"type:uuid" json:"payment_id,omitempty"`
	DiscountPaise int        `gorm:"not null;default:0" json:"discount_paise"`
	RedeemedAt    time.Time  `gorm:"type:timestamptz;not null;index:idx_coupon_redemptions_user_redeemed,priority:2,sort:desc" json:"redeemed_at"`
}
