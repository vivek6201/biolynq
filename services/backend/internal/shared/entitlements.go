package shared

import (
	"context"

	"github.com/google/uuid"
)

// FeatureAccess describes whether a feature is enabled on a plan and its optional numeric limit (-1 = unlimited).
type FeatureAccess struct {
	Enabled bool
	Limit   *int
}

// EntitlementsSnapshot is a service-agnostic view of a user's active plan entitlements.
type EntitlementsSnapshot struct {
	Plan     string
	Features map[string]FeatureAccess
}

// Has returns true if featureKey is enabled on this snapshot.
func (e *EntitlementsSnapshot) Has(featureKey string) bool {
	if e == nil || e.Features == nil {
		return false
	}
	v, ok := e.Features[featureKey]
	return ok && v.Enabled
}

// Limit returns the numeric limit for featureKey (-1 means unlimited, 0 means disabled/missing).
func (e *EntitlementsSnapshot) Limit(featureKey string) int {
	if e == nil || e.Features == nil {
		return 0
	}
	v, ok := e.Features[featureKey]
	if !ok || !v.Enabled || v.Limit == nil {
		return 0
	}
	return *v.Limit
}

// UserEntitlementResolver resolves the effective plan entitlements for a given user.
type UserEntitlementResolver func(ctx context.Context, userID uuid.UUID) (*EntitlementsSnapshot, error)
