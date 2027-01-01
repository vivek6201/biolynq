package plan

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	planrepo "github.com/vivek6201/biolynq/internal/repository/plan"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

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
