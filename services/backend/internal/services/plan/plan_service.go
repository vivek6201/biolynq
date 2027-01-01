package plan

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	planrepo "github.com/vivek6201/biolynq/internal/repository/plan"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

const (
	planCacheTTL       = 5 * time.Minute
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

// Service manages the dynamic feature catalog, plans, cached entitlements, and user assignments.
type Service struct {
	repo  planrepo.Repository
	cache cache.Store
	keys  cache.Keys
}

// NewService constructs a plan Service.
func NewService(repo planrepo.Repository, store cache.Store) *Service {
	return &Service{
		repo:  repo,
		cache: store,
	}
}

// ListFeatures returns the full platform feature catalog for admin dropdowns.
func (s *Service) ListFeatures(ctx context.Context) ([]models.Feature, error) {
	items, err := s.repo.ListFeatures(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.Feature{}
	}
	return items, nil
}

// CreateFeature registers a new capability in the platform feature catalog.
func (s *Service) CreateFeature(ctx context.Context, in CreateFeatureInput) (*models.Feature, error) {
	in.Key = strings.ToLower(strings.TrimSpace(in.Key))
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Category = strings.ToLower(strings.TrimSpace(in.Category))
	if in.Category == "" {
		in.Category = "general"
	}

	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	if !slugRegex.MatchString(in.Key) {
		return nil, fmt.Errorf("%w: key must be 3-64 lowercase letters, numbers, _ or -", shared.ErrInvalidInput)
	}

	f := &models.Feature{
		Key:         in.Key,
		Name:        in.Name,
		Description: in.Description,
		ValueType:   in.ValueType,
		Category:    in.Category,
		IsAvailable: in.IsAvailable,
	}
	if err := s.repo.CreateFeature(ctx, f); err != nil {
		if errors.Is(err, dberr.ErrConflict) {
			return nil, fmt.Errorf("%w: feature key already exists", shared.ErrInvalidInput)
		}
		return nil, err
	}
	return f, nil
}

// UpdateFeature modifies a catalog feature's metadata, value type, or availability status.
func (s *Service) UpdateFeature(ctx context.Context, key string, in UpdateFeatureInput) (*models.Feature, error) {
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	f, err := s.repo.FindFeatureByKey(ctx, key)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	if in.Name != nil {
		f.Name = strings.TrimSpace(*in.Name)
	}
	if in.Description != nil {
		f.Description = strings.TrimSpace(*in.Description)
	}
	if in.ValueType != nil {
		f.ValueType = *in.ValueType
	}
	if in.Category != nil {
		cat := strings.ToLower(strings.TrimSpace(*in.Category))
		if cat == "" {
			cat = "general"
		}
		f.Category = cat
	}
	if in.IsAvailable != nil {
		f.IsAvailable = *in.IsAvailable
	}
	if err := s.repo.UpdateFeature(ctx, f); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, s.keys.Build("plan", "public"))
	}
	return f, nil
}

// ListPublicPlans returns active public plans for /pricing, cached in Redis.
func (s *Service) ListPublicPlans(ctx context.Context) ([]models.Plan, error) {
	cacheKey := s.keys.Build("plan", "public")
	if cached, ok := shared.ReadCachedJSON[[]models.Plan](ctx, s.cache, cacheKey); ok && cached != nil {
		return *cached, nil
	}
	plans, err := s.repo.ListPlans(ctx, false, false)
	if err != nil {
		return nil, err
	}
	if plans == nil {
		plans = []models.Plan{}
	}
	shared.WriteCachedJSON(ctx, s.cache, cacheKey, &plans, planCacheTTL)
	return plans, nil
}

// ListAllPlans returns all plans (including private enterprise and inactive) for the admin console.
func (s *Service) ListAllPlans(ctx context.Context) ([]models.Plan, error) {
	plans, err := s.repo.ListPlans(ctx, true, true)
	if err != nil {
		return nil, err
	}
	if plans == nil {
		plans = []models.Plan{}
	}
	return plans, nil
}

// ResolveEntitlements loads a plan's dynamic feature map from cache or Postgres.
func (s *Service) ResolveEntitlements(ctx context.Context, slug string) (*Entitlements, error) {
	normalized := strings.ToLower(strings.TrimSpace(slug))
	if normalized == "" {
		normalized = models.UserPlanFree
	}
	cacheKey := s.keys.Build("plan", "ent", normalized)
	if cached, ok := shared.ReadCachedJSON[Entitlements](ctx, s.cache, cacheKey); ok && cached != nil {
		return cached, nil
	}

	p, err := s.repo.FindPlanBySlug(ctx, normalized)
	if err != nil || !p.IsActive {
		if (errors.Is(err, dberr.ErrNotFound) || (err == nil && !p.IsActive)) && normalized != models.UserPlanFree {
			p, err = s.repo.FindPlanBySlug(ctx, models.UserPlanFree)
		}
		if err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return &Entitlements{Plan: models.UserPlanFree, Features: map[string]FeatureValue{}}, nil
			}
			return nil, err
		}
	}

	ent := &Entitlements{
		Plan:     p.Slug,
		Features: make(map[string]FeatureValue, len(p.Features)),
	}
	for _, pf := range p.Features {
		ent.Features[pf.FeatureKey] = FeatureValue{
			Enabled: pf.Enabled,
			Limit:   pf.LimitValue,
		}
	}
	shared.WriteCachedJSON(ctx, s.cache, cacheKey, ent, planCacheTTL)
	return ent, nil
}

// CreatePlan validates inputs and creates a new public or private enterprise plan.
func (s *Service) CreatePlan(ctx context.Context, in CreatePlanInput) (*models.Plan, error) {
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Badge = strings.TrimSpace(in.Badge)

	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	if !slugRegex.MatchString(in.Slug) {
		return nil, fmt.Errorf("%w: slug must be 3-64 lowercase letters, numbers, _ or -", shared.ErrInvalidInput)
	}

	pf, err := s.validateAndBuildFeatures(ctx, in.Features)
	if err != nil {
		return nil, err
	}

	p := &models.Plan{
		Slug:            in.Slug,
		Name:            in.Name,
		Description:     in.Description,
		Badge:           in.Badge,
		PriceMonthlyINR: in.PriceMonthlyINR,
		PriceAnnualINR:  in.PriceAnnualINR,
		IsPublic:        in.IsPublic,
		IsDefault:       false,
		IsActive:        in.IsActive,
	}
	if err := s.repo.CreatePlan(ctx, p, pf); err != nil {
		if errors.Is(err, dberr.ErrConflict) {
			return nil, fmt.Errorf("%w: plan slug already exists", shared.ErrInvalidInput)
		}
		return nil, err
	}
	s.invalidatePlanCache(ctx, p.Slug)
	return p, nil
}

// UpdatePlan modifies plan metadata, pricing, and/or replaces its attached feature list.
func (s *Service) UpdatePlan(ctx context.Context, id uuid.UUID, in UpdatePlanInput) (*models.Plan, error) {
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}

	p, err := s.repo.FindPlanByID(ctx, id)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}

	if in.Name != nil {
		p.Name = strings.TrimSpace(*in.Name)
	}
	if in.Description != nil {
		p.Description = strings.TrimSpace(*in.Description)
	}
	if in.Badge != nil {
		p.Badge = strings.TrimSpace(*in.Badge)
	}
	if in.PriceMonthlyINR != nil {
		p.PriceMonthlyINR = *in.PriceMonthlyINR
	}
	if in.PriceAnnualINR != nil {
		p.PriceAnnualINR = *in.PriceAnnualINR
	}
	if in.IsPublic != nil {
		p.IsPublic = *in.IsPublic
	}
	if in.IsActive != nil {
		p.IsActive = *in.IsActive
	}

	replaceFeatures := false
	var pf []models.PlanFeature
	if in.Features != nil {
		replaceFeatures = true
		pf, err = s.validateAndBuildFeatures(ctx, *in.Features)
		if err != nil {
			return nil, err
		}
	}

	if err := s.repo.UpdatePlan(ctx, p, replaceFeatures, pf); err != nil {
		return nil, err
	}
	s.invalidatePlanCache(ctx, p.Slug)
	return p, nil
}

// DeletePlan soft-deletes a plan if it is not the default plan and has no assigned users.
func (s *Service) DeletePlan(ctx context.Context, id uuid.UUID) error {
	p, err := s.repo.FindPlanByID(ctx, id)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrNotFound
		}
		return err
	}
	if p.IsDefault {
		return ErrPlanInUse
	}
	count, err := s.repo.CountUsersOnPlan(ctx, p.Slug)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrPlanInUse
	}
	if err := s.repo.DeletePlan(ctx, id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrNotFound
		}
		return err
	}
	s.invalidatePlanCache(ctx, p.Slug)
	return nil
}

// AssignUserPlan assigns any existing active plan (including custom enterprise plans)
// to a user and invalidates their cached sessions so changes take effect immediately.
func (s *Service) AssignUserPlan(ctx context.Context, userID uuid.UUID, in AssignUserPlanInput) (*models.Plan, error) {
	in.PlanSlug = strings.ToLower(strings.TrimSpace(in.PlanSlug))
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}

	p, err := s.repo.FindPlanBySlug(ctx, in.PlanSlug)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	if !p.IsActive {
		return nil, fmt.Errorf("%w: cannot assign an inactive plan", shared.ErrInvalidInput)
	}

	expiresAt := in.ExpiresAt
	if p.IsDefault {
		expiresAt = nil
	}

	hashes, err := s.repo.AssignUserPlan(ctx, userID, p.Slug, expiresAt)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	if s.cache != nil {
		for _, h := range hashes {
			_ = s.cache.Delete(ctx, s.keys.Build("sess", "user", h))
		}
	}
	return p, nil
}

func (s *Service) validateAndBuildFeatures(ctx context.Context, inputs []PlanFeatureInput) ([]models.PlanFeature, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	keys := make([]string, 0, len(inputs))
	seen := make(map[string]struct{}, len(inputs))
	out := make([]models.PlanFeature, 0, len(inputs))

	for _, f := range inputs {
		key := strings.ToLower(strings.TrimSpace(f.FeatureKey))
		if key == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("%w: duplicate feature key %q", shared.ErrInvalidInput, key)
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
		out = append(out, models.PlanFeature{
			FeatureKey: key,
			Enabled:    f.Enabled,
			LimitValue: f.LimitValue,
		})
	}

	exists, err := s.repo.FeaturesExist(ctx, keys)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("%w: one or more feature keys do not exist in the catalog", shared.ErrInvalidInput)
	}
	return out, nil
}

func (s *Service) invalidatePlanCache(ctx context.Context, slug string) {
	if s.cache == nil {
		return
	}
	_ = s.cache.Delete(
		ctx,
		s.keys.Build("plan", "public"),
		s.keys.Build("plan", "ent", strings.ToLower(strings.TrimSpace(slug))),
	)
	// Refresh cached user session principals so updated plan features/limits
	// show up immediately in /v1/auth/me without logging anyone out.
	_ = s.cache.DeletePrefix(ctx, s.keys.Build("sess", "user")+":")
}
