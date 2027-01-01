package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	analyticssvc "github.com/vivek6201/biolynq/internal/services/analytics"
	profilesvc "github.com/vivek6201/biolynq/internal/services/profile"
	"github.com/vivek6201/biolynq/internal/services/shortener"
	"github.com/vivek6201/biolynq/internal/shared"
)

func testIntPtr(v int) *int { return &v }

func freeSnapshot() *shared.EntitlementsSnapshot {
	return &shared.EntitlementsSnapshot{
		Plan: "free",
		Features: map[string]shared.FeatureAccess{
			"max_short_links":    {Enabled: true, Limit: testIntPtr(1)},
			"max_analytics_days": {Enabled: true, Limit: testIntPtr(7)},
		},
	}
}

func proSnapshot() *shared.EntitlementsSnapshot {
	return &shared.EntitlementsSnapshot{
		Plan: "pro",
		Features: map[string]shared.FeatureAccess{
			"max_short_links":    {Enabled: true, Limit: testIntPtr(-1)},
			"custom_aliases":     {Enabled: true},
			"link_expiration":    {Enabled: true},
			"all_themes":         {Enabled: true},
			"custom_bg":          {Enabled: true},
			"hide_branding":      {Enabled: true},
			"max_analytics_days": {Enabled: true, Limit: testIntPtr(90)},
			"full_breakdowns":    {Enabled: true},
			"bot_filter":         {Enabled: true},
		},
	}
}

func TestShortenerEntitlementsEnforcement(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	repo := newFakeShortLinkRepo()

	svc := shortener.NewShortenerService(repo, nil).
		WithEntitlements(func(context.Context, uuid.UUID) (*shared.EntitlementsSnapshot, error) {
			return freeSnapshot(), nil
		})

	// Custom alias rejected on Free.
	_, err := svc.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
		TargetURL: "https://example.com",
		Alias:     "myalias",
	})
	if !errors.Is(err, shared.ErrPlanFeatureRequired) {
		t.Fatalf("expected ErrPlanFeatureRequired for custom alias, got %v", err)
	}

	// Expiry rejected on Free create.
	future := time.Now().Add(24 * time.Hour)
	_, err = svc.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
		TargetURL: "https://example.com",
		ExpiresAt: &future,
	})
	if !errors.Is(err, shared.ErrPlanFeatureRequired) {
		t.Fatalf("expected ErrPlanFeatureRequired for expires_at, got %v", err)
	}

	// First auto-generated link succeeds within limit=1.
	first, err := svc.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
		TargetURL: "https://example.com/1",
	})
	if err != nil {
		t.Fatalf("expected first short link to succeed, got %v", err)
	}

	// Expiry rejected on Free update too.
	_, err = svc.UpdateShortLink(ctx, userID, first.ID, shortener.UpdateShortLinkInput{
		ExpiresAt: &future,
	})
	if !errors.Is(err, shared.ErrPlanFeatureRequired) {
		t.Fatalf("expected ErrPlanFeatureRequired on update expires_at, got %v", err)
	}

	// Second active link hits max_short_links=1.
	_, err = svc.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
		TargetURL: "https://example.com/2",
	})
	if !errors.Is(err, shared.ErrPlanLimitReached) {
		t.Fatalf("expected ErrPlanLimitReached on 2nd short link, got %v", err)
	}

	// Pro allows unlimited links, custom alias, and expiry.
	proSvc := shortener.NewShortenerService(repo, nil).
		WithEntitlements(func(context.Context, uuid.UUID) (*shared.EntitlementsSnapshot, error) {
			return proSnapshot(), nil
		})
	created, err := proSvc.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
		TargetURL: "https://example.com/pro",
		Alias:     "proalias",
		ExpiresAt: &future,
	})
	if err != nil {
		t.Fatalf("expected pro short link to succeed, got %v", err)
	}
	if !created.IsCustomAlias || created.ExpiresAt == nil {
		t.Fatalf("expected custom alias and expiry to be set, got %+v", created)
	}

	// Clearing expiry works cleanly.
	cleared, err := proSvc.UpdateShortLink(ctx, userID, created.ID, shortener.UpdateShortLinkInput{
		ClearExpiresAt: true,
	})
	if err != nil || cleared.ExpiresAt != nil {
		t.Fatalf("expected ClearExpiresAt to clear expiry, got %v (err=%v)", cleared.ExpiresAt, err)
	}

	// Pause -> try to re-enable while Free user is already over max_short_links=1 -> blocked.
	inactive := false
	active := true
	paused, err := proSvc.UpdateShortLink(ctx, userID, created.ID, shortener.UpdateShortLinkInput{
		IsActive: &inactive,
	})
	if err != nil || paused.IsActive {
		t.Fatalf("expected short link to pause, got active=%v err=%v", paused.IsActive, err)
	}
	if _, err := svc.UpdateShortLink(ctx, userID, created.ID, shortener.UpdateShortLinkInput{
		IsActive: &active,
	}); !errors.Is(err, shared.ErrPlanLimitReached) {
		t.Fatalf("expected ErrPlanLimitReached on re-enable bypass attempt, got %v", err)
	}
}

func TestProfileEntitlementsEnforcement(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	repo := newStubProfileRepo()
	repo.seed(&models.Profile{
		ID:          uuid.New(),
		UserID:      userID,
		Username:    "creator",
		DisplayName: "Creator",
		ThemeConfig: json.RawMessage(`{"preset":"midnight"}`),
	})

	freeSvc := profilesvc.NewProfileService(repo, nil).
		WithEntitlements(func(context.Context, uuid.UUID) (*shared.EntitlementsSnapshot, error) {
			return freeSnapshot(), nil
		})

	// Free theme preset allowed.
	if _, err := freeSvc.UpdateMyProfile(ctx, userID, profilesvc.UpdateProfileInput{
		ThemeConfig: json.RawMessage(`{"preset":"minimal"}`),
	}); err != nil {
		t.Fatalf("expected free theme preset to succeed, got %v", err)
	}

	// Paid theme blocked on Free.
	if _, err := freeSvc.UpdateMyProfile(ctx, userID, profilesvc.UpdateProfileInput{
		ThemeConfig: json.RawMessage(`{"preset":"sakura"}`),
	}); !errors.Is(err, shared.ErrPlanFeatureRequired) {
		t.Fatalf("expected ErrPlanFeatureRequired for paid theme, got %v", err)
	}

	// Custom background blocked on Free.
	if _, err := freeSvc.UpdateMyProfile(ctx, userID, profilesvc.UpdateProfileInput{
		ThemeConfig: json.RawMessage(`{"preset":"minimal","background_image":"https://cdn.example.com/bg.png"}`),
	}); !errors.Is(err, shared.ErrPlanFeatureRequired) {
		t.Fatalf("expected ErrPlanFeatureRequired for custom_bg, got %v", err)
	}

	// Hide branding blocked on Free.
	if _, err := freeSvc.UpdateMyProfile(ctx, userID, profilesvc.UpdateProfileInput{
		ThemeConfig: json.RawMessage(`{"preset":"minimal","hide_branding":true}`),
	}); !errors.Is(err, shared.ErrPlanFeatureRequired) {
		t.Fatalf("expected ErrPlanFeatureRequired for hide_branding, got %v", err)
	}

	// Pro allows all three.
	proSvc := profilesvc.NewProfileService(repo, nil).
		WithEntitlements(func(context.Context, uuid.UUID) (*shared.EntitlementsSnapshot, error) {
			return proSnapshot(), nil
		})
	if _, err := proSvc.UpdateMyProfile(ctx, userID, profilesvc.UpdateProfileInput{
		ThemeConfig: json.RawMessage(`{"preset":"sakura","background_image":"https://cdn.example.com/bg.png","hide_branding":true}`),
	}); err != nil {
		t.Fatalf("expected pro theme update to succeed, got %v", err)
	}

	// Mark profile published and verify expired/Free plan masks paid visual perks on public bio page.
	published := true
	if _, err := proSvc.UpdateMyProfile(ctx, userID, profilesvc.UpdateProfileInput{
		IsPublished: &published,
	}); err != nil {
		t.Fatalf("expected publish to succeed, got %v", err)
	}
	pub, err := freeSvc.GetPublicProfile(ctx, "creator")
	if err != nil {
		t.Fatalf("expected public profile to load, got %v", err)
	}
	var masked map[string]any
	if err := json.Unmarshal(pub.ThemeConfig, &masked); err != nil {
		t.Fatalf("invalid masked theme_config: %v", err)
	}
	if masked["preset"] != "midnight" {
		t.Fatalf("expected paid preset to fall back to midnight, got %v", masked["preset"])
	}
	if _, hasBG := masked["background_image"]; hasBG {
		t.Fatalf("expected background_image to be masked on Free, got %v", masked["background_image"])
	}
	if hide, _ := masked["hide_branding"].(bool); hide {
		t.Fatalf("expected hide_branding to be masked to false on Free")
	}
}

func TestAnalyticsEntitlementsEnforcement(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	repo := &stubAnalyticsRepo{}

	today := time.Now().UTC().Format("2006-01-02")
	sixDaysAgo := time.Now().UTC().AddDate(0, 0, -6).Format("2006-01-02")
	thirtyDaysAgo := time.Now().UTC().AddDate(0, 0, -29).Format("2006-01-02")

	freeSvc := analyticssvc.NewAnalyticsService(repo, nil, nil, nil, nil).
		WithEntitlements(func(context.Context, uuid.UUID) (*shared.EntitlementsSnapshot, error) {
			return freeSnapshot(), nil
		})

	// 30d range rejected on Free (max_analytics_days=7).
	if _, err := freeSvc.GetOwnerOverview(ctx, userID, analyticssvc.QueryParams{
		From:        thirtyDaysAgo,
		To:          today,
		IncludeBots: true,
	}); !errors.Is(err, shared.ErrPlanLimitReached) {
		t.Fatalf("expected ErrPlanLimitReached for 30d on Free, got %v", err)
	}

	// Bot filtering rejected on Free.
	if _, err := freeSvc.GetOwnerOverview(ctx, userID, analyticssvc.QueryParams{
		From:        sixDaysAgo,
		To:          today,
		IncludeBots: false,
	}); !errors.Is(err, shared.ErrPlanFeatureRequired) {
		t.Fatalf("expected ErrPlanFeatureRequired for bot_filter on Free, got %v", err)
	}

	// 7d + include_bots=true succeeds and returns non-nil empty breakdown slices.
	report, err := freeSvc.GetOwnerOverview(ctx, userID, analyticssvc.QueryParams{
		From:        sixDaysAgo,
		To:          today,
		IncludeBots: true,
	})
	if err != nil {
		t.Fatalf("expected 7d overview to succeed on Free, got %v", err)
	}
	if report.Breakdowns.Referrers == nil || report.Breakdowns.Devices == nil || report.Breakdowns.UTMCampaigns == nil {
		t.Fatalf("expected non-nil empty breakdown slices on Free, got %+v", report.Breakdowns)
	}

	// Pro allows 30d + bot filtering.
	proSvc := analyticssvc.NewAnalyticsService(repo, nil, nil, nil, nil).
		WithEntitlements(func(context.Context, uuid.UUID) (*shared.EntitlementsSnapshot, error) {
			return proSnapshot(), nil
		})
	if _, err := proSvc.GetOwnerOverview(ctx, userID, analyticssvc.QueryParams{
		From:        thirtyDaysAgo,
		To:          today,
		IncludeBots: false,
	}); err != nil {
		t.Fatalf("expected 30d + bot filter to succeed on Pro, got %v", err)
	}
}
