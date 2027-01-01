package plan

import (
	"errors"
	"regexp"
	"time"

	"github.com/vivek6201/biolynq/internal/models"
)

const (
	planCacheTTL        = 5 * time.Minute
	publicPlansCacheKey = "plan:public"
)

var slugRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,62}[a-z0-9]$`)

// ErrPlanInUse is returned when attempting to delete a plan that still has users or is marked default.
var ErrPlanInUse = errors.New("plan cannot be deleted while it is default or assigned to users")

// FeatureValue represents the resolved state of a single feature for a plan.
type FeatureValue struct {
	Enabled bool `json:"enabled"`
	Limit   *int `json:"limit,omitempty"` // -1 means unlimited when present
}

// Entitlements is a dynamic, DB-driven map of feature_key -> FeatureValue.
type Entitlements struct {
	Plan     string                  `json:"plan"`
	Features map[string]FeatureValue `json:"features"`
}

// Has returns true if the feature is enabled on this plan.
func (e *Entitlements) Has(featureKey string) bool {
	if e == nil || e.Features == nil {
		return false
	}
	v, ok := e.Features[featureKey]
	return ok && v.Enabled
}

// Limit returns the numeric limit for a feature (-1 means unlimited, 0 means disabled/missing).
func (e *Entitlements) Limit(featureKey string) int {
	if e == nil || e.Features == nil {
		return 0
	}
	v, ok := e.Features[featureKey]
	if !ok || !v.Enabled || v.Limit == nil {
		return 0
	}
	return *v.Limit
}

// PlanFeatureInput specifies a feature selection from the admin dropdown.
type PlanFeatureInput struct {
	FeatureKey string `json:"feature_key" validate:"required,max=64"`
	Enabled    bool   `json:"enabled"`
	LimitValue *int   `json:"limit_value"`
}

// CreateFeatureInput holds fields to register a new feature in the platform catalog.
type CreateFeatureInput struct {
	Key         string                  `json:"key" validate:"required,min=3,max=64"`
	Name        string                  `json:"name" validate:"required,min=2,max=120"`
	Description string                  `json:"description" validate:"omitempty,max=300"`
	ValueType   models.FeatureValueType `json:"value_type" validate:"required,oneof=boolean limit"`
	Category    string                  `json:"category" validate:"omitempty,max=40"`
	IsAvailable bool                    `json:"is_available"`
}

// UpdateFeatureInput holds partial updates for an existing feature catalog item.
type UpdateFeatureInput struct {
	Name        *string                  `json:"name" validate:"omitempty,min=2,max=120"`
	Description *string                  `json:"description" validate:"omitempty,max=300"`
	ValueType   *models.FeatureValueType `json:"value_type" validate:"omitempty,oneof=boolean limit"`
	Category    *string                  `json:"category" validate:"omitempty,max=40"`
	IsAvailable *bool                    `json:"is_available"`
}

// CreatePlanInput holds fields to create a new public or custom enterprise plan.
type CreatePlanInput struct {
	Slug            string             `json:"slug" validate:"required,min=3,max=64"`
	Name            string             `json:"name" validate:"required,min=2,max=120"`
	Description     string             `json:"description" validate:"omitempty,max=500"`
	Badge           string             `json:"badge" validate:"omitempty,max=40"`
	PriceMonthlyINR int                `json:"price_monthly_inr" validate:"min=0"`
	PriceAnnualINR  int                `json:"price_annual_inr" validate:"min=0"`
	IsPublic        bool               `json:"is_public"`
	IsActive        bool               `json:"is_active"`
	Features        []PlanFeatureInput `json:"features" validate:"dive"`
}

// UpdatePlanInput holds partial updates for an existing plan.
type UpdatePlanInput struct {
	Name            *string             `json:"name" validate:"omitempty,min=2,max=120"`
	Description     *string             `json:"description" validate:"omitempty,max=500"`
	Badge           *string             `json:"badge" validate:"omitempty,max=40"`
	PriceMonthlyINR *int                `json:"price_monthly_inr" validate:"omitempty,min=0"`
	PriceAnnualINR  *int                `json:"price_annual_inr" validate:"omitempty,min=0"`
	IsPublic        *bool               `json:"is_public"`
	IsActive        *bool               `json:"is_active"`
	Features        *[]PlanFeatureInput `json:"features"`
}

// AssignUserPlanInput assigns any plan (including custom/enterprise) to a user.
type AssignUserPlanInput struct {
	PlanSlug  string     `json:"plan_slug" validate:"required,min=2,max=64"`
	ExpiresAt *time.Time `json:"expires_at"`
}
