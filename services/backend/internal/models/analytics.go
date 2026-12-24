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
	ID             uuid.UUID           `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	TargetType     AnalyticsTargetType `gorm:"type:varchar(24);not null;index:idx_click_target_time,priority:1"`
	TargetID       uuid.UUID           `gorm:"type:uuid;not null;index:idx_click_target_time,priority:2"`
	OwnerUserID    uuid.UUID           `gorm:"type:uuid;not null;index:idx_click_owner_time,priority:1"`
	Country        string              `gorm:"type:varchar(2);not null;default:''"`
	Region         string              `gorm:"type:varchar(120);not null;default:''"`
	City           string              `gorm:"type:varchar(120);not null;default:''"`
	DeviceType     string              `gorm:"type:varchar(24);not null;default:''"`
	OS             string              `gorm:"type:varchar(64);not null;default:''"`
	Browser        string              `gorm:"type:varchar(64);not null;default:''"`
	ReferrerDomain string              `gorm:"type:varchar(255);not null;default:''"`
	UTMSource      string              `gorm:"type:varchar(120);not null;default:''"`
	UTMMedium      string              `gorm:"type:varchar(120);not null;default:''"`
	UTMCampaign    string              `gorm:"type:varchar(120);not null;default:''"`
	IPHash         string              `gorm:"type:varchar(64);not null;default:''"`
	IsBot          bool                `gorm:"not null;default:false;index"`
	OccurredAt     time.Time           `gorm:"type:timestamptz;not null;index:idx_click_target_time,priority:3;index:idx_click_owner_time,priority:2;index:idx_click_occurred_at"`
}

// DailyLinkStat stores pre-aggregated daily metrics per link or profile page.
type DailyLinkStat struct {
	TargetType     AnalyticsTargetType `gorm:"type:varchar(24);primaryKey"`
	TargetID       uuid.UUID           `gorm:"type:uuid;primaryKey"`
	StatDate       time.Time           `gorm:"type:date;primaryKey"`
	OwnerUserID    uuid.UUID           `gorm:"type:uuid;not null;index"`
	TotalClicks    int64               `gorm:"not null;default:0"`
	UniqueVisitors int64               `gorm:"not null;default:0"`
	BotClicks      int64               `gorm:"not null;default:0"`
	UpdatedAt      time.Time           `gorm:"type:timestamptz;not null"`
}

// DailyAppStat stores pre-aggregated platform-wide daily metrics for the admin dashboard.
type DailyAppStat struct {
	StatDate             time.Time `gorm:"type:date;primaryKey"`
	TotalProfileViews    int64     `gorm:"not null;default:0"`
	TotalBioLinkClicks   int64     `gorm:"not null;default:0"`
	TotalShortLinkClicks int64     `gorm:"not null;default:0"`
	UniqueVisitors       int64     `gorm:"not null;default:0"`
	BotClicks            int64     `gorm:"not null;default:0"`
	UpdatedAt            time.Time `gorm:"type:timestamptz;not null"`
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
