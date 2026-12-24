package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	analyticsrepo "github.com/vivek6201/biolynq/internal/repository/analytics"
	analyticssvc "github.com/vivek6201/biolynq/internal/services/analytics"
	"github.com/vivek6201/biolynq/internal/shared"
)

type stubAnalyticsRepo struct {
	targetSummary analyticsrepo.SummaryStats
	targetSeries  []analyticsrepo.TimeSeriesPoint
	ownerSummary  analyticsrepo.SummaryStats
	appSummary    analyticsrepo.AppSummaryStats
	topLinks      []analyticsrepo.TopLinkItem
	lastBots      bool
	lastLimit     int
}

func (s *stubAnalyticsRepo) GetTargetSummaryAndSeries(_ context.Context, _ models.AnalyticsTargetType, _, _ uuid.UUID, _ analyticsrepo.DateRange) (analyticsrepo.SummaryStats, []analyticsrepo.TimeSeriesPoint, error) {
	return s.targetSummary, s.targetSeries, nil
}

func (s *stubAnalyticsRepo) GetTargetBreakdowns(_ context.Context, _ models.AnalyticsTargetType, _, _ uuid.UUID, f analyticsrepo.BreakdownFilter) (analyticsrepo.Breakdowns, error) {
	s.lastBots = f.IncludeBots
	s.lastLimit = f.Limit
	return analyticsrepo.Breakdowns{
		Referrers: []analyticsrepo.BreakdownItem{{Value: "instagram.com", Count: 5}},
	}, nil
}

func (s *stubAnalyticsRepo) GetOwnerSummaryAndSeries(_ context.Context, _ uuid.UUID, _ analyticsrepo.DateRange) (analyticsrepo.SummaryStats, []analyticsrepo.TimeSeriesPoint, error) {
	return s.ownerSummary, []analyticsrepo.TimeSeriesPoint{}, nil
}

func (s *stubAnalyticsRepo) GetOwnerBreakdowns(_ context.Context, _ uuid.UUID, f analyticsrepo.BreakdownFilter) (analyticsrepo.Breakdowns, error) {
	s.lastBots = f.IncludeBots
	s.lastLimit = f.Limit
	return analyticsrepo.Breakdowns{}, nil
}

func (s *stubAnalyticsRepo) GetTopLinksByOwner(_ context.Context, _ uuid.UUID, _ analyticsrepo.DateRange, _ int) ([]analyticsrepo.TopLinkItem, error) {
	return s.topLinks, nil
}

func (s *stubAnalyticsRepo) GetAppSummaryAndSeries(_ context.Context, _ analyticsrepo.DateRange) (analyticsrepo.AppSummaryStats, []analyticsrepo.AppTimeSeriesPoint, error) {
	return s.appSummary, []analyticsrepo.AppTimeSeriesPoint{}, nil
}

func (s *stubAnalyticsRepo) GetAppBreakdowns(_ context.Context, f analyticsrepo.BreakdownFilter) (analyticsrepo.Breakdowns, error) {
	s.lastBots = f.IncludeBots
	s.lastLimit = f.Limit
	return analyticsrepo.Breakdowns{}, nil
}

func (s *stubAnalyticsRepo) GetTopLinksGlobal(_ context.Context, _ analyticsrepo.DateRange, _ int) ([]analyticsrepo.TopLinkItem, error) {
	return s.topLinks, nil
}

func TestAnalyticsServiceValidationAndOwnership(t *testing.T) {
	ctx := context.Background()
	ownerA := uuid.New()
	ownerB := uuid.New()

	profiles := newStubProfileRepo()
	profA := &models.Profile{ID: uuid.New(), UserID: ownerA, Username: "alice", IsPublished: true}
	profB := &models.Profile{ID: uuid.New(), UserID: ownerB, Username: "bob", IsPublished: true}
	profiles.seed(profA)
	profiles.seed(profB)

	shortRepo := newStubShortLinkRepo()
	bioRepo := newStubBioLinkRepo(shortRepo)

	bioA := &models.BioLink{ProfileID: profA.ID, Title: "Site", URL: "https://alice.dev", IsActive: true}
	_ = bioRepo.Create(ctx, bioA)

	shortA := &models.ShortLink{UserID: ownerA, Code: "alice1", TargetURL: "https://alice.dev", IsActive: true}
	_ = shortRepo.Create(ctx, shortA)

	repo := &stubAnalyticsRepo{
		targetSummary: analyticsrepo.SummaryStats{TotalClicks: 12, UniqueVisitors: 8, BotClicks: 1},
		ownerSummary:  analyticsrepo.SummaryStats{TotalClicks: 25, UniqueVisitors: 15, BotClicks: 2},
		appSummary:    analyticsrepo.AppSummaryStats{TotalProfileViews: 100, TotalBioLinkClicks: 40, TotalShortLinkClicks: 60},
		topLinks:      []analyticsrepo.TopLinkItem{{TargetType: models.AnalyticsTargetShortLink, TargetID: shortA.ID, TotalClicks: 12}},
	}

	svc := analyticssvc.NewAnalyticsService(repo, profiles, bioRepo, shortRepo, nil)

	// 1. Invalid date range rejected
	if _, err := svc.GetOwnerOverview(ctx, ownerA, analyticssvc.QueryParams{From: "2026-12-20", To: "2026-12-10"}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for from > to, got %v", err)
	}
	if _, err := svc.GetOwnerOverview(ctx, ownerA, analyticssvc.QueryParams{From: "2024-01-01", To: "2026-01-01"}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for >365d range, got %v", err)
	}

	// 2. Invalid target type rejected
	if _, err := svc.GetLinkAnalytics(ctx, ownerA, "invalid_type", bioA.ID, analyticssvc.QueryParams{}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for bad targetType, got %v", err)
	}

	// 3. Ownership enforced: ownerB cannot read ownerA's bio_link or short_link
	if _, err := svc.GetLinkAnalytics(ctx, ownerB, "bio_link", bioA.ID, analyticssvc.QueryParams{}); !errors.Is(err, shared.ErrBioLinkNotFound) {
		t.Fatalf("expected ErrBioLinkNotFound for cross-user bio_link, got %v", err)
	}
	if _, err := svc.GetLinkAnalytics(ctx, ownerB, "short_link", shortA.ID, analyticssvc.QueryParams{}); !errors.Is(err, shared.ErrShortLinkNotFound) {
		t.Fatalf("expected ErrShortLinkNotFound for cross-user short_link, got %v", err)
	}

	// 4. Owner reads own short_link report with clamped limit
	report, err := svc.GetLinkAnalytics(ctx, ownerA, "short_link", shortA.ID, analyticssvc.QueryParams{
		From:        "2026-12-01",
		To:          "2026-12-24",
		IncludeBots: true,
		Limit:       999,
	})
	if err != nil {
		t.Fatalf("GetLinkAnalytics: %v", err)
	}
	if report.Summary.TotalClicks != 12 || !report.IncludeBots || repo.lastLimit != 50 {
		t.Fatalf("unexpected report=%+v lastLimit=%d", report, repo.lastLimit)
	}

	// 5. Profile analytics & owner overview & admin overview
	profReport, err := svc.GetProfileAnalytics(ctx, ownerA, analyticssvc.QueryParams{})
	if err != nil || profReport.TargetID != profA.ID || profReport.TargetType != models.AnalyticsTargetProfileView {
		t.Fatalf("GetProfileAnalytics: err=%v, report=%+v", err, profReport)
	}
	ownerReport, err := svc.GetOwnerOverview(ctx, ownerA, analyticssvc.QueryParams{})
	if err != nil || ownerReport.Summary.TotalClicks != 23 || len(ownerReport.TopLinks) != 1 {
		t.Fatalf("GetOwnerOverview: err=%v, report=%+v", err, ownerReport)
	}
	appReport, err := svc.GetAppOverview(ctx, analyticssvc.QueryParams{})
	if err != nil || appReport.Summary.TotalProfileViews != 100 {
		t.Fatalf("GetAppOverview: err=%v, report=%+v", err, appReport)
	}
	topReport, err := svc.GetTopLinksGlobal(ctx, analyticssvc.QueryParams{})
	if err != nil || len(topReport.TopLinks) != 1 {
		t.Fatalf("GetTopLinksGlobal: err=%v, report=%+v", err, topReport)
	}
}
