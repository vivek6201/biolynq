package analytics

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	analyticsrepo "github.com/vivek6201/biolynq/internal/repository/analytics"
	"github.com/vivek6201/biolynq/internal/shared"
)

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
