package models

import (
	"time"

	"github.com/google/uuid"
)

// AnalyticsTargetType identifies what entity a telemetry event belongs to.
type AnalyticsTargetType string

const (
	AnalyticsTargetBioLink     AnalyticsTargetType = "bio_link"
	AnalyticsTargetShortLink   AnalyticsTargetType = "short_link"
	AnalyticsTargetProfileView AnalyticsTargetType = "profile_view"
)

// ClickEvent stores enriched click and page-view telemetry events ingested by the worker.
type ClickEvent struct {
	ID             uuid.UUID           `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	TargetType     AnalyticsTargetType `gorm:"type:varchar(24);not null;index:idx_click_target_time,priority:1" json:"target_type"`
	TargetID       uuid.UUID           `gorm:"type:uuid;not null;index:idx_click_target_time,priority:2" json:"target_id"`
	OwnerUserID    uuid.UUID           `gorm:"type:uuid;not null;index:idx_click_owner_time,priority:1" json:"owner_user_id"`
	Country        string              `gorm:"type:varchar(2);not null;default:''" json:"country"`
	Region         string              `gorm:"type:varchar(120);not null;default:''" json:"region"`
	City           string              `gorm:"type:varchar(120);not null;default:''" json:"city"`
	DeviceType     string              `gorm:"type:varchar(24);not null;default:''" json:"device_type"`
	OS             string              `gorm:"type:varchar(64);not null;default:''" json:"os"`
	Browser        string              `gorm:"type:varchar(64);not null;default:''" json:"browser"`
	ReferrerDomain string              `gorm:"type:varchar(255);not null;default:''" json:"referrer_domain"`
	UTMSource      string              `gorm:"type:varchar(120);not null;default:''" json:"utm_source"`
	UTMMedium      string              `gorm:"type:varchar(120);not null;default:''" json:"utm_medium"`
	UTMCampaign    string              `gorm:"type:varchar(120);not null;default:''" json:"utm_campaign"`
	IPHash         string              `gorm:"type:varchar(64);not null;default:''" json:"ip_hash"`
	IsBot          bool                `gorm:"not null;default:false;index" json:"is_bot"`
	OccurredAt     time.Time           `gorm:"type:timestamptz;not null;index:idx_click_target_time,priority:3;index:idx_click_owner_time,priority:2;index:idx_click_occurred_at" json:"occurred_at"`
}

// DailyLinkStat stores pre-aggregated daily metrics per link or profile page.
type DailyLinkStat struct {
	TargetType     AnalyticsTargetType `gorm:"type:varchar(24);primaryKey" json:"target_type"`
	TargetID       uuid.UUID           `gorm:"type:uuid;primaryKey" json:"target_id"`
	StatDate       time.Time           `gorm:"type:date;primaryKey" json:"stat_date"`
	OwnerUserID    uuid.UUID           `gorm:"type:uuid;not null;index" json:"owner_user_id"`
	TotalClicks    int64               `gorm:"not null;default:0" json:"total_clicks"`
	UniqueVisitors int64               `gorm:"not null;default:0" json:"unique_visitors"`
	BotClicks      int64               `gorm:"not null;default:0" json:"bot_clicks"`
	UpdatedAt      time.Time           `gorm:"type:timestamptz;not null" json:"updated_at"`
}

// DailyAppStat stores pre-aggregated platform-wide daily metrics for the admin dashboard.
type DailyAppStat struct {
	StatDate             time.Time `gorm:"type:date;primaryKey" json:"stat_date"`
	TotalProfileViews    int64     `gorm:"not null;default:0" json:"total_profile_views"`
	TotalBioLinkClicks   int64     `gorm:"not null;default:0" json:"total_bio_link_clicks"`
	TotalShortLinkClicks int64     `gorm:"not null;default:0" json:"total_short_link_clicks"`
	UniqueVisitors       int64     `gorm:"not null;default:0" json:"unique_visitors"`
	BotClicks            int64     `gorm:"not null;default:0" json:"bot_clicks"`
	UpdatedAt            time.Time `gorm:"type:timestamptz;not null" json:"updated_at"`
}

// RawClickEvent represents an un-enriched click or page-view event emitted on the hot path.
type RawClickEvent struct {
	TargetType  AnalyticsTargetType `json:"target_type"`
	TargetID    uuid.UUID           `json:"target_id"`
	OwnerUserID uuid.UUID           `json:"owner_user_id"`
	RawIP       string              `json:"raw_ip"`
	UserAgent   string              `json:"user_agent"`
	Referer     string              `json:"referer"`
	UTMSource   string              `json:"utm_source"`
	UTMMedium   string              `json:"utm_medium"`
	UTMCampaign string              `json:"utm_campaign"`
	OccurredAt  time.Time           `json:"occurred_at"`
}
