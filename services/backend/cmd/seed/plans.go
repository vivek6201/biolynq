package main

import (
	"context"
	"fmt"
	"log/slog"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vivek6201/biolynq/internal/models"
)

func intPtr(v int) *int { return &v }

var defaultFeatures = []models.Feature{
	{Key: "max_short_links", Name: "Active short links limit", Description: "Maximum active short links (-1 = unlimited)", ValueType: models.FeatureTypeLimit, Category: "links", IsAvailable: true, SortOrder: 1},
	{Key: "custom_aliases", Name: "Custom short aliases", Description: "Allow custom /s/your-alias URLs", ValueType: models.FeatureTypeBoolean, Category: "links", IsAvailable: true, SortOrder: 2},
	{Key: "link_expiration", Name: "Short-link expiration dates", Description: "Allow setting expiry timestamps on short links", ValueType: models.FeatureTypeBoolean, Category: "links", IsAvailable: true, SortOrder: 3},
	{Key: "all_themes", Name: "All 14 themes (incl. anime)", Description: "Unlock all designer and anime-inspired bio themes", ValueType: models.FeatureTypeBoolean, Category: "themes", IsAvailable: true, SortOrder: 4},
	{Key: "custom_bg", Name: "Custom backgrounds & GIFs", Description: "Upload custom background images or animated GIFs", ValueType: models.FeatureTypeBoolean, Category: "themes", IsAvailable: true, SortOrder: 5},
	{Key: "max_analytics_days", Name: "Analytics retention (days)", Description: "Number of days of analytics history accessible", ValueType: models.FeatureTypeLimit, Category: "analytics", IsAvailable: true, SortOrder: 6},
	{Key: "full_breakdowns", Name: "9-dimension breakdowns", Description: "Unlock full UTM, city, device, OS, browser, referrer", ValueType: models.FeatureTypeBoolean, Category: "analytics", IsAvailable: true, SortOrder: 7},
	{Key: "bot_filter", Name: "Bot filter toggle", Description: "Filter known bots from analytics reports", ValueType: models.FeatureTypeBoolean, Category: "analytics", IsAvailable: true, SortOrder: 8},
	{Key: "hide_branding", Name: "Hide BioLynq footer badge", Description: "Remove the Join BioLynq badge from public bio pages", ValueType: models.FeatureTypeBoolean, Category: "branding", IsAvailable: true, SortOrder: 9},
	{Key: "link_scheduling", Name: "Link scheduling", Description: "Schedule bio links with starts_at and ends_at", ValueType: models.FeatureTypeBoolean, Category: "links", IsAvailable: false, SortOrder: 10},
	{Key: "max_bio_forms", Name: "Custom Bio Forms limit", Description: "Number of email/contact forms (-1 = unlimited)", ValueType: models.FeatureTypeLimit, Category: "forms", IsAvailable: false, SortOrder: 11},
	{Key: "password_links", Name: "Password-protected short links", Description: "Protect /s/ links with an Argon2id passcode", ValueType: models.FeatureTypeBoolean, Category: "links", IsAvailable: false, SortOrder: 12},
	{Key: "smart_routing", Name: "Smart device & geo routing", Description: "Route visitors by device OS or country", ValueType: models.FeatureTypeBoolean, Category: "links", IsAvailable: false, SortOrder: 13},
	{Key: "csv_export", Name: "Analytics CSV export", Description: "Export analytics data as CSV downloads", ValueType: models.FeatureTypeBoolean, Category: "analytics", IsAvailable: false, SortOrder: 14},
	{Key: "custom_domain", Name: "Custom domain", Description: "Connect a branded domain (links.yourbrand.com)", ValueType: models.FeatureTypeBoolean, Category: "branding", IsAvailable: false, SortOrder: 15},
}

type seedPlanDef struct {
	plan     models.Plan
	features []struct {
		key   string
		limit *int
	}
}

var defaultPlans = []seedPlanDef{
	{
		plan: models.Plan{
			Slug:        "free",
			Name:        "Free",
			Description: "Everything you need to launch your link-in-bio page.",
			Badge:       "",
			IsPublic:    true,
			IsDefault:   true,
			IsActive:    true,
			SortOrder:   1,
		},
		features: []struct {
			key   string
			limit *int
		}{
			{key: "max_short_links", limit: intPtr(10)},
			{key: "max_analytics_days", limit: intPtr(7)},
		},
	},
	{
		plan: models.Plan{
			Slug:            "basic",
			Name:            "Basic",
			Description:     "Unlock all 14 themes, custom aliases, and deeper analytics.",
			Badge:           "Most popular",
			PriceMonthlyUSD: 400,
			PriceAnnualUSD:  300,
			PriceMonthlyINR: 199,
			PriceAnnualINR:  149,
			IsPublic:        true,
			IsDefault:       false,
			IsActive:        true,
			SortOrder:       2,
		},
		features: []struct {
			key   string
			limit *int
		}{
			{key: "max_short_links", limit: intPtr(100)},
			{key: "custom_aliases"},
			{key: "link_expiration"},
			{key: "all_themes"},
			{key: "custom_bg"},
			{key: "max_analytics_days", limit: intPtr(30)},
			{key: "full_breakdowns"},
			{key: "bot_filter"},
			{key: "link_scheduling"},
			{key: "max_bio_forms", limit: intPtr(1)},
		},
	},
	{
		plan: models.Plan{
			Slug:            "pro",
			Name:            "Pro",
			Description:     "Remove BioLynq branding and scale without limits.",
			Badge:           "Full power",
			PriceMonthlyUSD: 900,
			PriceAnnualUSD:  700,
			PriceMonthlyINR: 399,
			PriceAnnualINR:  299,
			IsPublic:        true,
			IsDefault:       false,
			IsActive:        true,
			SortOrder:       3,
		},
		features: []struct {
			key   string
			limit *int
		}{
			{key: "max_short_links", limit: intPtr(-1)},
			{key: "custom_aliases"},
			{key: "link_expiration"},
			{key: "all_themes"},
			{key: "custom_bg"},
			{key: "max_analytics_days", limit: intPtr(90)},
			{key: "full_breakdowns"},
			{key: "bot_filter"},
			{key: "hide_branding"},
			{key: "link_scheduling"},
			{key: "max_bio_forms", limit: intPtr(-1)},
			{key: "password_links"},
			{key: "smart_routing"},
			{key: "csv_export"},
			{key: "custom_domain"},
		},
	},
}

func seedPlansAndFeatures(ctx context.Context, gdb *gorm.DB) error {
	if err := gdb.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "key"}}, DoNothing: true}).
		Create(&defaultFeatures).Error; err != nil {
		return fmt.Errorf("seed features: %w", err)
	}

	for _, def := range defaultPlans {
		plan := def.plan
		if err := gdb.WithContext(ctx).
			Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).
			Create(&plan).Error; err != nil {
			return fmt.Errorf("seed plan %q: %w", def.plan.Slug, err)
		}

		var persisted models.Plan
		if err := gdb.WithContext(ctx).Where("slug = ?", def.plan.Slug).First(&persisted).Error; err != nil {
			return fmt.Errorf("load plan %q: %w", def.plan.Slug, err)
		}

		mappings := make([]models.PlanFeature, 0, len(def.features))
		for _, f := range def.features {
			mappings = append(mappings, models.PlanFeature{
				PlanID:     persisted.ID,
				FeatureKey: f.key,
				Enabled:    true,
				LimitValue: f.limit,
			})
		}

		if err := gdb.WithContext(ctx).
			Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "plan_id"}, {Name: "feature_key"}},
				DoNothing: true,
			}).
			Create(&mappings).Error; err != nil {
			return fmt.Errorf("seed plan_features for %q: %w", def.plan.Slug, err)
		}
	}

	slog.Info("seeded feature catalog and default plans", "features", len(defaultFeatures), "plans", len(defaultPlans))
	return nil
}
