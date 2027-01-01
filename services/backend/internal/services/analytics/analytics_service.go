package analytics

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	analyticsrepo "github.com/vivek6201/biolynq/internal/repository/analytics"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	"github.com/vivek6201/biolynq/internal/shared"
)

const (
	defaultRangeDays   = 30
	maxRangeDays       = 365
	defaultLimit       = 10
	maxLimit           = 50
	analyticsCacheTTL  = 10 * time.Second
	analyticsNegTTL    = 5 * time.Second
	dateLayoutISO      = "2006-01-02"
)

// QueryParams holds validated query inputs for analytics endpoints.
type QueryParams struct {
	From        string
	To          string
	IncludeBots bool
	Limit       int
}

// TargetAnalyticsReport is returned for a single link or profile page.
type TargetAnalyticsReport struct {
	TargetType  models.AnalyticsTargetType      `json:"target_type"`
	TargetID    uuid.UUID                       `json:"target_id"`
	From        string                          `json:"from"`
	To          string                          `json:"to"`
	IncludeBots bool                            `json:"include_bots"`
	Summary     analyticsrepo.SummaryStats      `json:"summary"`
	TimeSeries  []analyticsrepo.TimeSeriesPoint `json:"time_series"`
	Breakdowns  analyticsrepo.Breakdowns        `json:"breakdowns"`
}

// OwnerOverviewReport is returned for a creator's dashboard across all owned entities.
type OwnerOverviewReport struct {
	From        string                          `json:"from"`
	To          string                          `json:"to"`
	IncludeBots bool                            `json:"include_bots"`
	Summary     analyticsrepo.SummaryStats      `json:"summary"`
	TimeSeries  []analyticsrepo.TimeSeriesPoint `json:"time_series"`
	TopLinks    []analyticsrepo.TopLinkItem     `json:"top_links"`
	Breakdowns  analyticsrepo.Breakdowns        `json:"breakdowns"`
}

// AppOverviewReport is returned for platform-wide admin analytics.
type AppOverviewReport struct {
	From        string                             `json:"from"`
	To          string                             `json:"to"`
	IncludeBots bool                               `json:"include_bots"`
	Summary     analyticsrepo.AppSummaryStats      `json:"summary"`
	TimeSeries  []analyticsrepo.AppTimeSeriesPoint `json:"time_series"`
	Breakdowns  analyticsrepo.Breakdowns           `json:"breakdowns"`
}

// TopLinksReport wraps a ranked list of top-performing links.
type TopLinksReport struct {
	From     string                      `json:"from"`
	To       string                      `json:"to"`
	TopLinks []analyticsrepo.TopLinkItem `json:"top_links"`
}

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

func emptyBreakdowns() analyticsrepo.Breakdowns {
	return analyticsrepo.Breakdowns{
		Referrers:    []analyticsrepo.BreakdownItem{},
		Devices:      []analyticsrepo.BreakdownItem{},
		OS:           []analyticsrepo.BreakdownItem{},
		Browsers:     []analyticsrepo.BreakdownItem{},
		Countries:    []analyticsrepo.BreakdownItem{},
		Cities:       []analyticsrepo.BreakdownItem{},
		UTMSources:   []analyticsrepo.BreakdownItem{},
		UTMMediums:   []analyticsrepo.BreakdownItem{},
		UTMCampaigns: []analyticsrepo.BreakdownItem{},
	}
}

func enforceAnalyticsEntitlements(dr analyticsrepo.DateRange, includeBots bool, ent *shared.EntitlementsSnapshot) error {
	if ent == nil {
		return nil
	}
	if days := ent.Limit("max_analytics_days"); days > 0 {
		now := time.Now().UTC()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		minFrom := today.AddDate(0, 0, -(days - 1))
		if dr.From.Before(minFrom) {
			return fmt.Errorf("%w: analytics history beyond %d days requires an upgraded plan", shared.ErrPlanLimitReached, days)
		}
	}
	if !includeBots && !ent.Has("bot_filter") {
		return fmt.Errorf("%w: bot filtering requires an upgraded plan", shared.ErrPlanFeatureRequired)
	}
	return nil
}

func (s *AnalyticsService) getOrLoadOwner(ctx context.Context, key string, loader func(context.Context) (OwnerOverviewReport, error)) (*OwnerOverviewReport, error) {
	return getOrLoad(ctx, s.cache, key, loader)
}

func getOrLoad[T any](ctx context.Context, c *cache.Cache, key string, loader func(context.Context) (T, error)) (*T, error) {
	var out T
	var err error
	if c != nil {
		out, err = cache.GetOrSet(ctx, c, key, analyticsCacheTTL, analyticsNegTTL, loader)
	} else {
		out, err = loader(ctx)
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func parseDateRange(rawFrom, rawTo string) (analyticsrepo.DateRange, error) {
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	to := today
	if s := strings.TrimSpace(rawTo); s != "" {
		parsed, err := time.Parse(dateLayoutISO, s)
		if err != nil {
			return analyticsrepo.DateRange{}, fmt.Errorf("%w: 'to' must be YYYY-MM-DD", shared.ErrInvalidInput)
		}
		to = parsed.UTC()
	}

	from := to.AddDate(0, 0, -(defaultRangeDays - 1))
	if s := strings.TrimSpace(rawFrom); s != "" {
		parsed, err := time.Parse(dateLayoutISO, s)
		if err != nil {
			return analyticsrepo.DateRange{}, fmt.Errorf("%w: 'from' must be YYYY-MM-DD", shared.ErrInvalidInput)
		}
		from = parsed.UTC()
	}

	if from.After(to) {
		return analyticsrepo.DateRange{}, fmt.Errorf("%w: 'from' must be on or before 'to'", shared.ErrInvalidInput)
	}
	if to.Sub(from) > time.Duration(maxRangeDays)*24*time.Hour {
		return analyticsrepo.DateRange{}, fmt.Errorf("%w: date range cannot exceed %d days", shared.ErrInvalidInput, maxRangeDays)
	}

	return analyticsrepo.DateRange{From: from, To: to}, nil
}

func parseLinkTargetType(raw string) (models.AnalyticsTargetType, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(models.AnalyticsTargetBioLink):
		return models.AnalyticsTargetBioLink, nil
	case string(models.AnalyticsTargetShortLink):
		return models.AnalyticsTargetShortLink, nil
	default:
		return "", fmt.Errorf("%w: target type must be bio_link or short_link", shared.ErrInvalidInput)
	}
}

func filterOutBots(summary analyticsrepo.SummaryStats, series []analyticsrepo.TimeSeriesPoint) (analyticsrepo.SummaryStats, []analyticsrepo.TimeSeriesPoint) {
	if summary.TotalClicks >= summary.BotClicks {
		summary.TotalClicks -= summary.BotClicks
	} else {
		summary.TotalClicks = 0
	}
	for i := range series {
		if series[i].TotalClicks >= series[i].BotClicks {
			series[i].TotalClicks -= series[i].BotClicks
		} else {
			series[i].TotalClicks = 0
		}
	}
	return summary, series
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}
