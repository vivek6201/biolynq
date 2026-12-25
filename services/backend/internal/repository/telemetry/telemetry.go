package telemetry

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vivek6201/biolynq/internal/models"
)

// LinkRollup holds daily click deltas for a single bio link, short link, or profile page.
type LinkRollup struct {
	TargetType     models.AnalyticsTargetType
	TargetID       uuid.UUID
	StatDate       time.Time
	OwnerUserID    uuid.UUID
	TotalClicks    int64
	UniqueVisitors int64
	BotClicks      int64
}

// AppRollup holds platform-wide daily metric deltas for the admin dashboard.
type AppRollup struct {
	StatDate             time.Time
	TotalProfileViews    int64
	TotalBioLinkClicks   int64
	TotalShortLinkClicks int64
	UniqueVisitors       int64
	BotClicks            int64
}

// Repository persists enriched click events and pre-aggregated daily rollups.
type Repository interface {
	SaveBatch(ctx context.Context, events []models.ClickEvent, linkRollups []LinkRollup, appRollups []AppRollup) error
}

type gormRepo struct {
	db *gorm.DB
}

// NewRepository returns a GORM-backed telemetry Repository.
func NewRepository(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func (r *gormRepo) SaveBatch(
	ctx context.Context,
	events []models.ClickEvent,
	linkRollups []LinkRollup,
	appRollups []AppRollup,
) error {
	if len(events) == 0 && len(linkRollups) == 0 && len(appRollups) == 0 {
		return nil
	}

	now := time.Now().UTC()

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(events) > 0 {
			if err := tx.CreateInBatches(events, 200).Error; err != nil {
				return err
			}
		}

		for _, lr := range linkRollups {
			row := models.DailyLinkStat{
				TargetType:     lr.TargetType,
				TargetID:       lr.TargetID,
				StatDate:       lr.StatDate,
				OwnerUserID:    lr.OwnerUserID,
				TotalClicks:    lr.TotalClicks,
				UniqueVisitors: lr.UniqueVisitors,
				BotClicks:      lr.BotClicks,
				UpdatedAt:      now,
			}
			err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{
					{Name: "target_type"},
					{Name: "target_id"},
					{Name: "stat_date"},
				},
				DoUpdates: clause.Assignments(map[string]any{
					"total_clicks":    gorm.Expr("daily_link_stats.total_clicks + ?", lr.TotalClicks),
					"unique_visitors": gorm.Expr("daily_link_stats.unique_visitors + ?", lr.UniqueVisitors),
					"bot_clicks":      gorm.Expr("daily_link_stats.bot_clicks + ?", lr.BotClicks),
					"updated_at":      now,
				}),
			}).Create(&row).Error
			if err != nil {
				return err
			}

			if lr.TargetType == models.AnalyticsTargetBioLink && lr.TotalClicks > 0 {
				if err := tx.Model(&models.BioLink{}).
					Where("id = ?", lr.TargetID).
					UpdateColumn("click_count", gorm.Expr("click_count + ?", lr.TotalClicks)).Error; err != nil {
					return err
				}
			}
			if lr.TargetType == models.AnalyticsTargetShortLink && lr.TotalClicks > 0 {
				if err := tx.Model(&models.ShortLink{}).
					Where("id = ?", lr.TargetID).
					UpdateColumn("click_count", gorm.Expr("click_count + ?", lr.TotalClicks)).Error; err != nil {
					return err
				}
				// Also increment click_count on any bio link pointing to this short link.
				if err := tx.Model(&models.BioLink{}).
					Where("short_link_id = ?", lr.TargetID).
					UpdateColumn("click_count", gorm.Expr("click_count + ?", lr.TotalClicks)).Error; err != nil {
					return err
				}
			}
		}

		for _, ar := range appRollups {
			row := models.DailyAppStat{
				StatDate:             ar.StatDate,
				TotalProfileViews:    ar.TotalProfileViews,
				TotalBioLinkClicks:   ar.TotalBioLinkClicks,
				TotalShortLinkClicks: ar.TotalShortLinkClicks,
				UniqueVisitors:       ar.UniqueVisitors,
				BotClicks:            ar.BotClicks,
				UpdatedAt:            now,
			}
			err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "stat_date"}},
				DoUpdates: clause.Assignments(map[string]any{
					"total_profile_views":     gorm.Expr("daily_app_stats.total_profile_views + ?", ar.TotalProfileViews),
					"total_bio_link_clicks":   gorm.Expr("daily_app_stats.total_bio_link_clicks + ?", ar.TotalBioLinkClicks),
					"total_short_link_clicks": gorm.Expr("daily_app_stats.total_short_link_clicks + ?", ar.TotalShortLinkClicks),
					"unique_visitors":         gorm.Expr("daily_app_stats.unique_visitors + ?", ar.UniqueVisitors),
					"bot_clicks":              gorm.Expr("daily_app_stats.bot_clicks + ?", ar.BotClicks),
					"updated_at":              now,
				}),
			}).Create(&row).Error
			if err != nil {
				return err
			}
		}

		return nil
	})
}
