package analytics

import (
	"context"
	"errors"
	"strconv"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	analyticsrepo "github.com/vivek6201/biolynq/internal/repository/analytics"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	"github.com/vivek6201/biolynq/internal/shared"
)

// AnalyticsService serves creator and platform-wide analytics reports with short-TTL caching.
type AnalyticsService struct {
	repo         analyticsrepo.Repository
	profiles     profilerepo.Repository
	bioLinks     linkrepo.BioLinkRepository
	shortLinks   linkrepo.ShortLinkRepository
	cache        *cache.Cache
	keys         cache.Keys
	entitlements shared.UserEntitlementResolver
}

// NewAnalyticsService constructs an AnalyticsService.
func NewAnalyticsService(
	repo analyticsrepo.Repository,
	profiles profilerepo.Repository,
	bioLinks linkrepo.BioLinkRepository,
	shortLinks linkrepo.ShortLinkRepository,
	cacheStore *cache.Cache,
) *AnalyticsService {
	return &AnalyticsService{
		repo:       repo,
		profiles:   profiles,
		bioLinks:   bioLinks,
		shortLinks: shortLinks,
		cache:      cacheStore,
	}
}

// WithEntitlements enables DB-driven plan retention, bot filter, and breakdown gating.
func (s *AnalyticsService) WithEntitlements(fn shared.UserEntitlementResolver) *AnalyticsService {
	s.entitlements = fn
	return s
}

// GetOwnerOverview returns aggregated analytics across all bio links, short links, and profile views owned by userID.
func (s *AnalyticsService) GetOwnerOverview(ctx context.Context, userID uuid.UUID, q QueryParams) (*OwnerOverviewReport, error) {
	dr, err := parseDateRange(q.From, q.To)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(q.Limit)

	includeBots := q.IncludeBots
	fullBreakdowns := true
	if s.entitlements != nil {
		ent, err := s.entitlements(ctx, userID)
		if err != nil {
			return nil, err
		}
		if err := enforceAnalyticsEntitlements(dr, includeBots, ent); err != nil {
			return nil, err
		}
		fullBreakdowns = ent.Has("full_breakdowns")
	}

	loader := func(loadCtx context.Context) (OwnerOverviewReport, error) {
		summary, series, err := s.repo.GetOwnerSummaryAndSeries(loadCtx, userID, dr)
		if err != nil {
			return OwnerOverviewReport{}, err
		}
		if !includeBots {
			summary, series = filterOutBots(summary, series)
		}
		topLinks, err := s.repo.GetTopLinksByOwner(loadCtx, userID, dr, limit)
		if err != nil {
			return OwnerOverviewReport{}, err
		}
		breakdowns := emptyBreakdowns()
		if fullBreakdowns {
			breakdowns, err = s.repo.GetOwnerBreakdowns(loadCtx, userID, analyticsrepo.BreakdownFilter{
				Range:       dr,
				IncludeBots: includeBots,
				Limit:       limit,
			})
			if err != nil {
				return OwnerOverviewReport{}, err
			}
		}
		return OwnerOverviewReport{
			From:        dr.From.Format(dateLayoutISO),
			To:          dr.To.Format(dateLayoutISO),
			IncludeBots: includeBots,
			Summary:     summary,
			TimeSeries:  series,
			TopLinks:    topLinks,
			Breakdowns:  breakdowns,
		}, nil
	}

	key := s.keys.Build("analytics", "owner", userID.String(), dr.From.Format(dateLayoutISO), dr.To.Format(dateLayoutISO), strconv.FormatBool(includeBots), strconv.FormatBool(fullBreakdowns), strconv.Itoa(limit))
	return s.getOrLoadOwner(ctx, key, loader)
}

// GetProfileAnalytics returns analytics for the authenticated creator's profile page.
func (s *AnalyticsService) GetProfileAnalytics(ctx context.Context, userID uuid.UUID, q QueryParams) (*TargetAnalyticsReport, error) {
	dr, err := parseDateRange(q.From, q.To)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(q.Limit)

	profile, err := s.profiles.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrProfileNotFound
		}
		return nil, err
	}

	return s.loadTargetReport(ctx, models.AnalyticsTargetProfileView, profile.ID, userID, dr, q.IncludeBots, limit)
}

// GetLinkAnalytics returns detailed analytics for a single bio_link or short_link owned by userID.
func (s *AnalyticsService) GetLinkAnalytics(ctx context.Context, userID uuid.UUID, rawTargetType string, targetID uuid.UUID, q QueryParams) (*TargetAnalyticsReport, error) {
	dr, err := parseDateRange(q.From, q.To)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(q.Limit)

	targetType, err := parseLinkTargetType(rawTargetType)
	if err != nil {
		return nil, err
	}

	switch targetType {
	case models.AnalyticsTargetBioLink:
		profile, err := s.profiles.FindByUserID(ctx, userID)
		if err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return nil, shared.ErrProfileNotFound
			}
			return nil, err
		}
		bioLink, err := s.bioLinks.FindByIDAndProfile(ctx, targetID, profile.ID)
		if err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return nil, shared.ErrBioLinkNotFound
			}
			return nil, err
		}
		// Shortened bio links route public clicks through /s/:code, so telemetry
		// events are recorded under target_type="short_link" with short_link_id.
		if bioLink.ShortLinkID != nil && *bioLink.ShortLinkID != uuid.Nil {
			report, err := s.loadTargetReport(ctx, models.AnalyticsTargetShortLink, *bioLink.ShortLinkID, userID, dr, q.IncludeBots, limit)
			if err != nil {
				return nil, err
			}
			report.TargetType = models.AnalyticsTargetBioLink
			report.TargetID = bioLink.ID
			return report, nil
		}
	case models.AnalyticsTargetShortLink:
		if _, err := s.shortLinks.FindByIDAndUser(ctx, targetID, userID); err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return nil, shared.ErrShortLinkNotFound
			}
			return nil, err
		}
	}

	return s.loadTargetReport(ctx, targetType, targetID, userID, dr, q.IncludeBots, limit)
}

// GetAppOverview returns platform-wide analytics for admins.
func (s *AnalyticsService) GetAppOverview(ctx context.Context, q QueryParams) (*AppOverviewReport, error) {
	dr, err := parseDateRange(q.From, q.To)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(q.Limit)

	loader := func(loadCtx context.Context) (AppOverviewReport, error) {
		summary, series, err := s.repo.GetAppSummaryAndSeries(loadCtx, dr)
		if err != nil {
			return AppOverviewReport{}, err
		}
		breakdowns, err := s.repo.GetAppBreakdowns(loadCtx, analyticsrepo.BreakdownFilter{
			Range:       dr,
			IncludeBots: q.IncludeBots,
			Limit:       limit,
		})
		if err != nil {
			return AppOverviewReport{}, err
		}
		return AppOverviewReport{
			From:        dr.From.Format(dateLayoutISO),
			To:          dr.To.Format(dateLayoutISO),
			IncludeBots: q.IncludeBots,
			Summary:     summary,
			TimeSeries:  series,
			Breakdowns:  breakdowns,
		}, nil
	}

	key := s.keys.Build("analytics", "app", dr.From.Format(dateLayoutISO), dr.To.Format(dateLayoutISO), strconv.FormatBool(q.IncludeBots), strconv.Itoa(limit))
	return getOrLoad(ctx, s.cache, key, loader)
}

// GetTopLinksGlobal returns the highest-clicked links across the platform for admins.
func (s *AnalyticsService) GetTopLinksGlobal(ctx context.Context, q QueryParams) (*TopLinksReport, error) {
	dr, err := parseDateRange(q.From, q.To)
	if err != nil {
		return nil, err
	}
	limit := normalizeLimit(q.Limit)

	loader := func(loadCtx context.Context) (TopLinksReport, error) {
		items, err := s.repo.GetTopLinksGlobal(loadCtx, dr, limit)
		if err != nil {
			return TopLinksReport{}, err
		}
		return TopLinksReport{
			From:     dr.From.Format(dateLayoutISO),
			To:       dr.To.Format(dateLayoutISO),
			TopLinks: items,
		}, nil
	}

	key := s.keys.Build("analytics", "app", "top-links", dr.From.Format(dateLayoutISO), dr.To.Format(dateLayoutISO), strconv.Itoa(limit))
	return getOrLoad(ctx, s.cache, key, loader)
}

func (s *AnalyticsService) loadTargetReport(
	ctx context.Context,
	targetType models.AnalyticsTargetType,
	targetID, ownerID uuid.UUID,
	dr analyticsrepo.DateRange,
	includeBots bool,
	limit int,
) (*TargetAnalyticsReport, error) {
	fullBreakdowns := true
	if s.entitlements != nil {
		ent, err := s.entitlements(ctx, ownerID)
		if err != nil {
			return nil, err
		}
		if err := enforceAnalyticsEntitlements(dr, includeBots, ent); err != nil {
			return nil, err
		}
		fullBreakdowns = ent.Has("full_breakdowns")
	}

	loader := func(loadCtx context.Context) (TargetAnalyticsReport, error) {
		summary, series, err := s.repo.GetTargetSummaryAndSeries(loadCtx, targetType, targetID, ownerID, dr)
		if err != nil {
			return TargetAnalyticsReport{}, err
		}
		if !includeBots {
			summary, series = filterOutBots(summary, series)
		}
		breakdowns := emptyBreakdowns()
		if fullBreakdowns {
			breakdowns, err = s.repo.GetTargetBreakdowns(loadCtx, targetType, targetID, ownerID, analyticsrepo.BreakdownFilter{
				Range:       dr,
				IncludeBots: includeBots,
				Limit:       limit,
			})
			if err != nil {
				return TargetAnalyticsReport{}, err
			}
		}
		return TargetAnalyticsReport{
			TargetType:  targetType,
			TargetID:    targetID,
			From:        dr.From.Format(dateLayoutISO),
			To:          dr.To.Format(dateLayoutISO),
			IncludeBots: includeBots,
			Summary:     summary,
			TimeSeries:  series,
			Breakdowns:  breakdowns,
		}, nil
	}

	key := s.keys.Build("analytics", "target", string(targetType), targetID.String(), dr.From.Format(dateLayoutISO), dr.To.Format(dateLayoutISO), strconv.FormatBool(includeBots), strconv.FormatBool(fullBreakdowns), strconv.Itoa(limit))
	return getOrLoad(ctx, s.cache, key, loader)
}

func (s *AnalyticsService) getOrLoadOwner(ctx context.Context, key string, loader func(context.Context) (OwnerOverviewReport, error)) (*OwnerOverviewReport, error) {
	return getOrLoad(ctx, s.cache, key, loader)
}
