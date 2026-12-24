package analytics

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/models"
)

// DateRange represents an inclusive UTC calendar-day range [From, To].
type DateRange struct {
	From time.Time
	To   time.Time
}

// EndExclusive returns the exclusive upper bound timestamp (start of the day after To).
func (r DateRange) EndExclusive() time.Time {
	return r.To.AddDate(0, 0, 1)
}

// BreakdownFilter scopes raw click_events dimensional queries.
type BreakdownFilter struct {
	Range       DateRange
	IncludeBots bool
	Limit       int
}

// SummaryStats holds aggregated totals for a link, profile, or creator overview.
// UniqueVisitors is the sum of daily HLL unique visitor estimates across the selected range.
type SummaryStats struct {
	TotalClicks    int64 `json:"total_clicks"`
	UniqueVisitors int64 `json:"unique_visitors"`
	BotClicks      int64 `json:"bot_clicks"`
}

// TimeSeriesPoint holds daily metrics for a link, profile, or creator overview.
type TimeSeriesPoint struct {
	Date           string `json:"date"`
	TotalClicks    int64  `json:"total_clicks"`
	UniqueVisitors int64  `json:"unique_visitors"`
	BotClicks      int64  `json:"bot_clicks"`
}

// AppSummaryStats holds platform-wide totals for the admin dashboard.
type AppSummaryStats struct {
	TotalProfileViews    int64 `json:"total_profile_views"`
	TotalBioLinkClicks   int64 `json:"total_bio_link_clicks"`
	TotalShortLinkClicks int64 `json:"total_short_link_clicks"`
	UniqueVisitors       int64 `json:"unique_visitors"`
	BotClicks            int64 `json:"bot_clicks"`
}

// AppTimeSeriesPoint holds platform-wide daily metrics for the admin dashboard.
type AppTimeSeriesPoint struct {
	Date                 string `json:"date"`
	TotalProfileViews    int64  `json:"total_profile_views"`
	TotalBioLinkClicks   int64  `json:"total_bio_link_clicks"`
	TotalShortLinkClicks int64  `json:"total_short_link_clicks"`
	UniqueVisitors       int64  `json:"unique_visitors"`
	BotClicks            int64  `json:"bot_clicks"`
}

// BreakdownItem represents a single dimension bucket and its event count.
type BreakdownItem struct {
	Value string `json:"value"`
	Count int64  `json:"count"`
}

// Breakdowns groups dimensional top-N counts from click_events.
type Breakdowns struct {
	Referrers    []BreakdownItem `json:"referrers"`
	Devices      []BreakdownItem `json:"devices"`
	OS           []BreakdownItem `json:"os"`
	Browsers     []BreakdownItem `json:"browsers"`
	Countries    []BreakdownItem `json:"countries"`
	Cities       []BreakdownItem `json:"cities"`
	UTMSources   []BreakdownItem `json:"utm_sources"`
	UTMMediums   []BreakdownItem `json:"utm_mediums"`
	UTMCampaigns []BreakdownItem `json:"utm_campaigns"`
}

// TopLinkItem summarizes a high-performing link across a date range.
type TopLinkItem struct {
	TargetType     models.AnalyticsTargetType `json:"target_type"`
	TargetID       uuid.UUID                  `json:"target_id"`
	OwnerUserID    uuid.UUID                  `json:"owner_user_id"`
	TotalClicks    int64                      `json:"total_clicks"`
	UniqueVisitors int64                      `json:"unique_visitors"`
	BotClicks      int64                      `json:"bot_clicks"`
}

// Repository defines read-only analytical queries across rollups and raw events.
type Repository interface {
	GetTargetSummaryAndSeries(ctx context.Context, targetType models.AnalyticsTargetType, targetID, ownerID uuid.UUID, r DateRange) (SummaryStats, []TimeSeriesPoint, error)
	GetTargetBreakdowns(ctx context.Context, targetType models.AnalyticsTargetType, targetID, ownerID uuid.UUID, filter BreakdownFilter) (Breakdowns, error)

	GetOwnerSummaryAndSeries(ctx context.Context, ownerID uuid.UUID, r DateRange) (SummaryStats, []TimeSeriesPoint, error)
	GetOwnerBreakdowns(ctx context.Context, ownerID uuid.UUID, filter BreakdownFilter) (Breakdowns, error)
	GetTopLinksByOwner(ctx context.Context, ownerID uuid.UUID, r DateRange, limit int) ([]TopLinkItem, error)

	GetAppSummaryAndSeries(ctx context.Context, r DateRange) (AppSummaryStats, []AppTimeSeriesPoint, error)
	GetAppBreakdowns(ctx context.Context, filter BreakdownFilter) (Breakdowns, error)
	GetTopLinksGlobal(ctx context.Context, r DateRange, limit int) ([]TopLinkItem, error)
}

type gormRepo struct {
	db *gorm.DB
}

// NewRepository returns a GORM-backed analytics Repository.
func NewRepository(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func (r *gormRepo) GetTargetSummaryAndSeries(
	ctx context.Context,
	targetType models.AnalyticsTargetType,
	targetID, ownerID uuid.UUID,
	dr DateRange,
) (SummaryStats, []TimeSeriesPoint, error) {
	var rows []struct {
		StatDate       time.Time
		TotalClicks    int64
		UniqueVisitors int64
		BotClicks      int64
	}
	err := r.db.WithContext(ctx).
		Model(&models.DailyLinkStat{}).
		Select("stat_date, total_clicks, unique_visitors, bot_clicks").
		Where("target_type = ? AND target_id = ? AND owner_user_id = ? AND stat_date >= ? AND stat_date <= ?",
			targetType, targetID, ownerID, dr.From, dr.To).
		Order("stat_date ASC").
		Scan(&rows).Error
	if err != nil {
		return SummaryStats{}, nil, err
	}

	var summary SummaryStats
	series := make([]TimeSeriesPoint, 0, len(rows))
	for _, row := range rows {
		summary.TotalClicks += row.TotalClicks
		summary.UniqueVisitors += row.UniqueVisitors
		summary.BotClicks += row.BotClicks
		series = append(series, TimeSeriesPoint{
			Date:           row.StatDate.Format("2006-01-02"),
			TotalClicks:    row.TotalClicks,
			UniqueVisitors: row.UniqueVisitors,
			BotClicks:      row.BotClicks,
		})
	}
	return summary, series, nil
}

func (r *gormRepo) GetTargetBreakdowns(
	ctx context.Context,
	targetType models.AnalyticsTargetType,
	targetID, ownerID uuid.UUID,
	filter BreakdownFilter,
) (Breakdowns, error) {
	scope := func(db *gorm.DB) *gorm.DB {
		q := db.Model(&models.ClickEvent{}).
			Where("target_type = ? AND target_id = ? AND owner_user_id = ? AND occurred_at >= ? AND occurred_at < ?",
				targetType, targetID, ownerID, filter.Range.From, filter.Range.EndExclusive())
		if !filter.IncludeBots {
			q = q.Where("is_bot = false")
		}
		return q
	}
	return r.loadBreakdowns(ctx, scope, filter.Limit)
}

func (r *gormRepo) GetOwnerSummaryAndSeries(
	ctx context.Context,
	ownerID uuid.UUID,
	dr DateRange,
) (SummaryStats, []TimeSeriesPoint, error) {
	var rows []struct {
		StatDate       time.Time
		TotalClicks    int64
		UniqueVisitors int64
		BotClicks      int64
	}
	err := r.db.WithContext(ctx).
		Model(&models.DailyLinkStat{}).
		Select("stat_date, SUM(total_clicks) AS total_clicks, SUM(unique_visitors) AS unique_visitors, SUM(bot_clicks) AS bot_clicks").
		Where("owner_user_id = ? AND stat_date >= ? AND stat_date <= ?", ownerID, dr.From, dr.To).
		Group("stat_date").
		Order("stat_date ASC").
		Scan(&rows).Error
	if err != nil {
		return SummaryStats{}, nil, err
	}

	var summary SummaryStats
	series := make([]TimeSeriesPoint, 0, len(rows))
	for _, row := range rows {
		summary.TotalClicks += row.TotalClicks
		summary.UniqueVisitors += row.UniqueVisitors
		summary.BotClicks += row.BotClicks
		series = append(series, TimeSeriesPoint{
			Date:           row.StatDate.Format("2006-01-02"),
			TotalClicks:    row.TotalClicks,
			UniqueVisitors: row.UniqueVisitors,
			BotClicks:      row.BotClicks,
		})
	}
	return summary, series, nil
}

func (r *gormRepo) GetOwnerBreakdowns(
	ctx context.Context,
	ownerID uuid.UUID,
	filter BreakdownFilter,
) (Breakdowns, error) {
	scope := func(db *gorm.DB) *gorm.DB {
		q := db.Model(&models.ClickEvent{}).
			Where("owner_user_id = ? AND occurred_at >= ? AND occurred_at < ?",
				ownerID, filter.Range.From, filter.Range.EndExclusive())
		if !filter.IncludeBots {
			q = q.Where("is_bot = false")
		}
		return q
	}
	return r.loadBreakdowns(ctx, scope, filter.Limit)
}

func (r *gormRepo) GetTopLinksByOwner(
	ctx context.Context,
	ownerID uuid.UUID,
	dr DateRange,
	limit int,
) ([]TopLinkItem, error) {
	var items []TopLinkItem
	err := r.db.WithContext(ctx).
		Model(&models.DailyLinkStat{}).
		Select("target_type, target_id, owner_user_id, SUM(total_clicks) AS total_clicks, SUM(unique_visitors) AS unique_visitors, SUM(bot_clicks) AS bot_clicks").
		Where("owner_user_id = ? AND target_type IN ? AND stat_date >= ? AND stat_date <= ?",
			ownerID,
			[]models.AnalyticsTargetType{models.AnalyticsTargetBioLink, models.AnalyticsTargetShortLink},
			dr.From, dr.To).
		Group("target_type, target_id, owner_user_id").
		Order("total_clicks DESC").
		Limit(limit).
		Scan(&items).Error
	if items == nil {
		items = []TopLinkItem{}
	}
	return items, err
}

func (r *gormRepo) GetAppSummaryAndSeries(
	ctx context.Context,
	dr DateRange,
) (AppSummaryStats, []AppTimeSeriesPoint, error) {
	var rows []models.DailyAppStat
	err := r.db.WithContext(ctx).
		Where("stat_date >= ? AND stat_date <= ?", dr.From, dr.To).
		Order("stat_date ASC").
		Find(&rows).Error
	if err != nil {
		return AppSummaryStats{}, nil, err
	}

	var summary AppSummaryStats
	series := make([]AppTimeSeriesPoint, 0, len(rows))
	for _, row := range rows {
		summary.TotalProfileViews += row.TotalProfileViews
		summary.TotalBioLinkClicks += row.TotalBioLinkClicks
		summary.TotalShortLinkClicks += row.TotalShortLinkClicks
		summary.UniqueVisitors += row.UniqueVisitors
		summary.BotClicks += row.BotClicks
		series = append(series, AppTimeSeriesPoint{
			Date:                 row.StatDate.Format("2006-01-02"),
			TotalProfileViews:    row.TotalProfileViews,
			TotalBioLinkClicks:   row.TotalBioLinkClicks,
			TotalShortLinkClicks: row.TotalShortLinkClicks,
			UniqueVisitors:       row.UniqueVisitors,
			BotClicks:            row.BotClicks,
		})
	}
	return summary, series, nil
}

func (r *gormRepo) GetAppBreakdowns(ctx context.Context, filter BreakdownFilter) (Breakdowns, error) {
	scope := func(db *gorm.DB) *gorm.DB {
		q := db.Model(&models.ClickEvent{}).
			Where("occurred_at >= ? AND occurred_at < ?",
				filter.Range.From, filter.Range.EndExclusive())
		if !filter.IncludeBots {
			q = q.Where("is_bot = false")
		}
		return q
	}
	return r.loadBreakdowns(ctx, scope, filter.Limit)
}

func (r *gormRepo) GetTopLinksGlobal(ctx context.Context, dr DateRange, limit int) ([]TopLinkItem, error) {
	var items []TopLinkItem
	err := r.db.WithContext(ctx).
		Model(&models.DailyLinkStat{}).
		Select("target_type, target_id, owner_user_id, SUM(total_clicks) AS total_clicks, SUM(unique_visitors) AS unique_visitors, SUM(bot_clicks) AS bot_clicks").
		Where("target_type IN ? AND stat_date >= ? AND stat_date <= ?",
			[]models.AnalyticsTargetType{models.AnalyticsTargetBioLink, models.AnalyticsTargetShortLink},
			dr.From, dr.To).
		Group("target_type, target_id, owner_user_id").
		Order("total_clicks DESC").
		Limit(limit).
		Scan(&items).Error
	if items == nil {
		items = []TopLinkItem{}
	}
	return items, err
}

func (r *gormRepo) loadBreakdowns(ctx context.Context, scope func(*gorm.DB) *gorm.DB, limit int) (Breakdowns, error) {
	if limit <= 0 {
		limit = 10
	}

	var out Breakdowns
	specs := []struct {
		column string
		dest   *[]BreakdownItem
	}{
		{"referrer_domain", &out.Referrers},
		{"device_type", &out.Devices},
		{"os", &out.OS},
		{"browser", &out.Browsers},
		{"country", &out.Countries},
		{"city", &out.Cities},
		{"utm_source", &out.UTMSources},
		{"utm_medium", &out.UTMMediums},
		{"utm_campaign", &out.UTMCampaigns},
	}

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(3) // bound concurrent DB queries per request to protect the connection pool
	for _, spec := range specs {
		g.Go(func() error {
			items, err := r.queryBreakdown(gCtx, scope, spec.column, limit)
			if err != nil {
				return err
			}
			*spec.dest = items
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return Breakdowns{}, err
	}
	return out, nil
}

// allowedBreakdownColumns prevents SQL identifier injection.
var allowedBreakdownColumns = map[string]struct{}{
	"referrer_domain": {},
	"device_type":     {},
	"os":              {},
	"browser":         {},
	"country":         {},
	"city":            {},
	"utm_source":      {},
	"utm_medium":      {},
	"utm_campaign":    {},
}

func (r *gormRepo) queryBreakdown(ctx context.Context, scope func(*gorm.DB) *gorm.DB, column string, limit int) ([]BreakdownItem, error) {
	if _, ok := allowedBreakdownColumns[column]; !ok {
		return nil, fmt.Errorf("analytics: unsupported breakdown column %q", column)
	}

	var items []BreakdownItem
	err := scope(r.db.WithContext(ctx)).
		Select(fmt.Sprintf("%s AS value, COUNT(*) AS count", column)).
		Where(fmt.Sprintf("%s <> ''", column)).
		Group(column).
		Order("count DESC").
		Limit(limit).
		Scan(&items).Error
	if items == nil {
		items = []BreakdownItem{}
	}
	return items, err
}
