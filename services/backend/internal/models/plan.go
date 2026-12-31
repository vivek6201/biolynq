package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FeatureValueType specifies whether a catalog feature is a boolean toggle or numeric limit.
type FeatureValueType string

const (
	FeatureTypeBoolean FeatureValueType = "boolean"
	FeatureTypeLimit   FeatureValueType = "limit"
)

// Feature represents a single capability in the platform feature catalog.
// It powers the admin dropdown when creating or editing plans.
type Feature struct {
	Key         string           `gorm:"type:varchar(64);primaryKey" json:"key"`
	Name        string           `gorm:"type:varchar(120);not null" json:"name"`
	Description string           `gorm:"type:varchar(300);not null;default:''" json:"description"`
	ValueType   FeatureValueType `gorm:"type:varchar(16);not null;default:'boolean'" json:"value_type"`
	Category    string           `gorm:"type:varchar(40);not null;default:'general';index" json:"category"`
	IsAvailable bool             `gorm:"not null;default:true" json:"is_available"`
	SortOrder   int              `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt   time.Time        `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt   time.Time        `gorm:"type:timestamptz;not null" json:"updated_at"`
}

// Plan represents a public (Free/Basic/Pro) or private custom/enterprise subscription plan.
type Plan struct {
	ID              uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Slug            string         `gorm:"type:varchar(64);uniqueIndex;not null" json:"slug"`
	Name            string         `gorm:"type:varchar(120);not null" json:"name"`
	Description     string         `gorm:"type:varchar(500);not null;default:''" json:"description"`
	Badge           string         `gorm:"type:varchar(40);not null;default:''" json:"badge"`
	PriceMonthlyUSD int            `gorm:"not null;default:0" json:"price_monthly_usd"` // cents
	PriceAnnualUSD  int            `gorm:"not null;default:0" json:"price_annual_usd"`  // cents per month billed annually
	PriceMonthlyINR int            `gorm:"not null;default:0" json:"price_monthly_inr"` // INR whole rupees
	PriceAnnualINR  int            `gorm:"not null;default:0" json:"price_annual_inr"`  // INR per month billed annually
	IsPublic        bool           `gorm:"not null;default:true;index" json:"is_public"`
	IsDefault       bool           `gorm:"not null;default:false" json:"is_default"`
	IsActive        bool           `gorm:"not null;default:true;index" json:"is_active"`
	SortOrder       int            `gorm:"not null;default:0" json:"sort_order"`
	Features        []PlanFeature  `gorm:"foreignKey:PlanID;constraint:OnDelete:CASCADE" json:"features,omitempty"`
	CreatedAt       time.Time      `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// PlanFeature binds a feature from the catalog to a plan with either an enabled flag
// or a numeric limit (-1 means unlimited).
type PlanFeature struct {
	PlanID     uuid.UUID `gorm:"type:uuid;primaryKey" json:"plan_id"`
	FeatureKey string    `gorm:"type:varchar(64);primaryKey" json:"feature_key"`
	Enabled    bool      `gorm:"not null;default:true" json:"enabled"`
	LimitValue *int      `gorm:"type:integer" json:"limit_value,omitempty"`
	Feature    *Feature  `gorm:"foreignKey:FeatureKey;references:Key;constraint:OnDelete:CASCADE" json:"feature,omitempty"`
}
