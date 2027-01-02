package models

import (
	"time"

	"github.com/google/uuid"
)

// PaymentStatus represents the lifecycle state of a one-time plan purchase.
type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "pending"
	PaymentStatusPaid     PaymentStatus = "paid"
	PaymentStatusFailed   PaymentStatus = "failed"
	PaymentStatusRefunded PaymentStatus = "refunded"
	PaymentStatusExpired  PaymentStatus = "expired"
)

// Payment records a single INR plan checkout attempt and its verified provider settlement.
type Payment struct {
	ID                uuid.UUID     `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID            uuid.UUID     `gorm:"type:uuid;not null;index:idx_payments_user_created,priority:1" json:"user_id"`
	PlanID            uuid.UUID     `gorm:"type:uuid;not null" json:"plan_id"`
	PlanSlug          string        `gorm:"type:varchar(64);not null" json:"plan_slug"`
	DurationMonths    int           `gorm:"not null" json:"duration_months"`
	AmountPaise       int           `gorm:"not null" json:"amount_paise"`
	DiscountPaise     int           `gorm:"not null;default:0" json:"discount_paise"`
	CouponCode        *string       `gorm:"type:varchar(40)" json:"coupon_code,omitempty"`
	Currency          string        `gorm:"type:varchar(3);not null;default:'INR'" json:"currency"`
	Status            PaymentStatus `gorm:"type:varchar(24);not null;default:'pending';index" json:"status"`
	Provider          string        `gorm:"type:varchar(32);not null" json:"provider"`
	ProviderOrderID   *string       `gorm:"type:varchar(128)" json:"provider_order_id,omitempty"`
	ProviderPaymentID *string       `gorm:"type:varchar(128)" json:"provider_payment_id,omitempty"`
	ProviderEventID   *string       `gorm:"type:varchar(128)" json:"provider_event_id,omitempty"`
	InvoiceNumber     *string       `gorm:"type:varchar(40);uniqueIndex" json:"invoice_number,omitempty"`
	FailureReason     string        `gorm:"type:varchar(300);not null;default:''" json:"failure_reason,omitempty"`
	PaidAt            *time.Time    `gorm:"type:timestamptz" json:"paid_at,omitempty"`
	PlanExpiresAt     *time.Time    `gorm:"type:timestamptz" json:"plan_expires_at,omitempty"`
	CreatedAt         time.Time     `gorm:"type:timestamptz;not null;index:idx_payments_user_created,priority:2,sort:desc" json:"created_at"`
	UpdatedAt         time.Time     `gorm:"type:timestamptz;not null" json:"updated_at"`
}
