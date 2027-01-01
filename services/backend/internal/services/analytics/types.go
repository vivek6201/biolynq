package analytics

import (
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	analyticsrepo "github.com/vivek6201/biolynq/internal/repository/analytics"
)

const (
	defaultRangeDays  = 30
	maxRangeDays      = 365
	defaultLimit      = 10
	maxLimit          = 50
	analyticsCacheTTL = 10 * time.Second
	analyticsNegTTL   = 5 * time.Second
	dateLayoutISO     = "2006-01-02"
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
