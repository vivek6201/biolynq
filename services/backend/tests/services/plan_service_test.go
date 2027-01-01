package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	plansvc "github.com/vivek6201/biolynq/internal/services/plan"
	"github.com/vivek6201/biolynq/internal/shared"
)

type fakePlanRepo struct {
	features  map[string]models.Feature
	plansByID map[uuid.UUID]*models.Plan
	bySlug    map[string]*models.Plan
	userCount map[string]int64
}

func newFakePlanRepo() *fakePlanRepo {
	return &fakePlanRepo{
		features: map[string]models.Feature{
			"max_short_links": {Key: "max_short_links", Name: "Short links", ValueType: models.FeatureTypeLimit},
			"custom_aliases":  {Key: "custom_aliases", Name: "Custom aliases", ValueType: models.FeatureTypeBoolean},
			"hide_branding":   {Key: "hide_branding", Name: "Hide branding", ValueType: models.FeatureTypeBoolean},
		},
		plansByID: make(map[uuid.UUID]*models.Plan),
		bySlug:    make(map[string]*models.Plan),
		userCount: make(map[string]int64),
	}
}

func (f *fakePlanRepo) ListFeatures(_ context.Context) ([]models.Feature, error) {
	out := make([]models.Feature, 0, len(f.features))
	for _, ft := range f.features {
		out = append(out, ft)
	}
	return out, nil
}

func (f *fakePlanRepo) CreateFeature(_ context.Context, ft *models.Feature) error {
	if _, exists := f.features[ft.Key]; exists {
		return dberr.ErrConflict
	}
	f.features[ft.Key] = *ft
	return nil
}

func (f *fakePlanRepo) FindFeatureByKey(_ context.Context, key string) (*models.Feature, error) {
	ft, ok := f.features[strings.ToLower(strings.TrimSpace(key))]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := ft
	return &cp, nil
}

func (f *fakePlanRepo) UpdateFeature(_ context.Context, ft *models.Feature) error {
	if _, ok := f.features[ft.Key]; !ok {
		return dberr.ErrNotFound
	}
	f.features[ft.Key] = *ft
	return nil
}

func (f *fakePlanRepo) FeaturesExist(_ context.Context, keys []string) (bool, error) {
	for _, k := range keys {
		if _, ok := f.features[k]; !ok {
			return false, nil
		}
	}
	return true, nil
}

func (f *fakePlanRepo) ListPlans(_ context.Context, includePrivate, includeInactive bool) ([]models.Plan, error) {
	var out []models.Plan
	for _, p := range f.plansByID {
		if !includePrivate && !p.IsPublic {
			continue
		}
		if !includeInactive && !p.IsActive {
			continue
		}
		out = append(out, *p)
	}
	return out, nil
}

func (f *fakePlanRepo) FindPlanByID(_ context.Context, id uuid.UUID) (*models.Plan, error) {
	p, ok := f.plansByID[id]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (f *fakePlanRepo) FindPlanBySlug(_ context.Context, slug string) (*models.Plan, error) {
	p, ok := f.bySlug[strings.ToLower(slug)]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (f *fakePlanRepo) CreatePlan(_ context.Context, p *models.Plan, features []models.PlanFeature) error {
	if _, exists := f.bySlug[strings.ToLower(p.Slug)]; exists {
		return dberr.ErrConflict
	}
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	p.Features = features
	cp := *p
	f.plansByID[p.ID] = &cp
	f.bySlug[strings.ToLower(p.Slug)] = &cp
	return nil
}

func (f *fakePlanRepo) UpdatePlan(_ context.Context, p *models.Plan, replaceFeatures bool, features []models.PlanFeature) error {
	existing, ok := f.plansByID[p.ID]
	if !ok {
		return dberr.ErrNotFound
	}
	cp := *p
	if replaceFeatures {
		cp.Features = features
	} else {
		cp.Features = existing.Features
	}
	f.plansByID[p.ID] = &cp
	f.bySlug[strings.ToLower(cp.Slug)] = &cp
	*p = cp
	return nil
}

func (f *fakePlanRepo) DeletePlan(_ context.Context, id uuid.UUID) error {
	p, ok := f.plansByID[id]
	if !ok {
		return dberr.ErrNotFound
	}
	delete(f.plansByID, id)
	delete(f.bySlug, strings.ToLower(p.Slug))
	return nil
}

func (f *fakePlanRepo) CountUsersOnPlan(_ context.Context, slug string) (int64, error) {
	return f.userCount[strings.ToLower(slug)], nil
}

func (f *fakePlanRepo) AssignUserPlan(_ context.Context, _ uuid.UUID, slug string, _ *time.Time) ([]string, error) {
	f.userCount[strings.ToLower(slug)]++
	return []string{"sess-hash-1"}, nil
}

func TestPlanServiceDynamicCatalogAndEnterprisePlans(t *testing.T) {
	ctx := context.Background()
	repo := newFakePlanRepo()
	cache := &trackingCacheStore{}
	svc := plansvc.NewService(repo, cache)

	// Seed default free plan
	limit10 := 10
	freePlan := &models.Plan{ID: uuid.New(), Slug: "free", Name: "Free", IsPublic: true, IsDefault: true, IsActive: true}
	_ = repo.CreatePlan(ctx, freePlan, []models.PlanFeature{
		{FeatureKey: "max_short_links", Enabled: true, LimitValue: &limit10},
	})

	// List features for admin dropdown
	features, err := svc.ListFeatures(ctx)
	if err != nil || len(features) != 3 {
		t.Fatalf("expected 3 catalog features, got %d err=%v", len(features), err)
	}

	// Reject unknown feature key
	if _, err := svc.CreatePlan(ctx, plansvc.CreatePlanInput{
		Slug:     "bad-plan",
		Name:     "Bad",
		IsPublic: true,
		IsActive: true,
		Features: []plansvc.PlanFeatureInput{{FeatureKey: "nonexistent", Enabled: true}},
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for unknown feature, got %v", err)
	}

	// Create custom private enterprise plan
	unlimited := -1
	entPlan, err := svc.CreatePlan(ctx, plansvc.CreatePlanInput{
		Slug:            "enterprise-acme",
		Name:            "Acme Enterprise",
		PriceMonthlyINR: 7999,
		IsPublic:        false,
		IsActive:        true,
		Features: []plansvc.PlanFeatureInput{
			{FeatureKey: "max_short_links", Enabled: true, LimitValue: &unlimited},
			{FeatureKey: "custom_aliases", Enabled: true},
			{FeatureKey: "hide_branding", Enabled: true},
		},
	})
	if err != nil {
		t.Fatalf("CreatePlan enterprise failed: %v", err)
	}

	// Public list excludes private enterprise plan
	pub, err := svc.ListPublicPlans(ctx)
	if err != nil || len(pub) != 1 || pub[0].Slug != "free" {
		t.Fatalf("expected only free in public plans, got %+v err=%v", pub, err)
	}

	// Admin list includes private enterprise plan
	all, err := svc.ListAllPlans(ctx)
	if err != nil || len(all) != 2 {
		t.Fatalf("expected 2 plans in admin list, got %d err=%v", len(all), err)
	}

	// Resolve entitlements for enterprise plan
	ent, err := svc.ResolveEntitlements(ctx, "enterprise-acme")
	if err != nil {
		t.Fatalf("ResolveEntitlements failed: %v", err)
	}
	if !ent.Has("hide_branding") || !ent.Has("custom_aliases") || ent.Limit("max_short_links") != -1 {
		t.Fatalf("unexpected enterprise entitlements: %+v", ent)
	}

	// Unknown plan slug falls back safely to free
	fallback, err := svc.ResolveEntitlements(ctx, "unknown-plan")
	if err != nil || fallback.Plan != "free" || fallback.Limit("max_short_links") != 10 {
		t.Fatalf("expected fallback to free entitlements, got %+v err=%v", fallback, err)
	}

	// Cannot delete default plan
	if err := svc.DeletePlan(ctx, freePlan.ID); !errors.Is(err, plansvc.ErrPlanInUse) {
		t.Fatalf("expected ErrPlanInUse deleting default plan, got %v", err)
	}

	// Assign enterprise plan to a user & verify session cache invalidation
	userID := uuid.New()
	assigned, err := svc.AssignUserPlan(ctx, userID, plansvc.AssignUserPlanInput{PlanSlug: "enterprise-acme"})
	if err != nil || assigned.Slug != "enterprise-acme" {
		t.Fatalf("AssignUserPlan failed: %v", err)
	}

	// Cannot delete plan while assigned to user
	if err := svc.DeletePlan(ctx, entPlan.ID); !errors.Is(err, plansvc.ErrPlanInUse) {
		t.Fatalf("expected ErrPlanInUse deleting assigned plan, got %v", err)
	}

	// Update plan removes hide_branding and invalidates cache
	newFeatures := []plansvc.PlanFeatureInput{{FeatureKey: "custom_aliases", Enabled: true}}
	updated, err := svc.UpdatePlan(ctx, entPlan.ID, plansvc.UpdatePlanInput{Features: &newFeatures})
	if err != nil || len(updated.Features) != 1 {
		t.Fatalf("UpdatePlan failed: %+v err=%v", updated, err)
	}
	entAfter, err := svc.ResolveEntitlements(ctx, "enterprise-acme")
	if err != nil || entAfter.Has("hide_branding") || !entAfter.Has("custom_aliases") {
		t.Fatalf("expected updated entitlements without hide_branding, got %+v err=%v", entAfter, err)
	}
}
