package plan

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
)

// Repository defines the swappable persistence contract for plans, features, and user plan assignments.
type Repository interface {
	ListFeatures(ctx context.Context) ([]models.Feature, error)
	FindFeatureByKey(ctx context.Context, key string) (*models.Feature, error)
	CreateFeature(ctx context.Context, f *models.Feature) error
	UpdateFeature(ctx context.Context, f *models.Feature) error
	FeaturesExist(ctx context.Context, keys []string) (bool, error)
	ListPlans(ctx context.Context, includePrivate, includeInactive bool) ([]models.Plan, error)
	FindPlanByID(ctx context.Context, id uuid.UUID) (*models.Plan, error)
	FindPlanBySlug(ctx context.Context, slug string) (*models.Plan, error)
	CreatePlan(ctx context.Context, p *models.Plan, features []models.PlanFeature) error
	UpdatePlan(ctx context.Context, p *models.Plan, replaceFeatures bool, features []models.PlanFeature) error
	DeletePlan(ctx context.Context, id uuid.UUID) error
	CountUsersOnPlan(ctx context.Context, slug string) (int64, error)
	AssignUserPlan(ctx context.Context, userID uuid.UUID, slug string, expiresAt *time.Time) ([]string, error)
}

type gormRepo struct {
	db *gorm.DB
}

// NewRepository returns a GORM-backed plan Repository.
func NewRepository(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func (r *gormRepo) ListFeatures(ctx context.Context) ([]models.Feature, error) {
	var items []models.Feature
	err := r.db.WithContext(ctx).
		Order("is_available DESC, category ASC, name ASC").
		Find(&items).Error
	return items, err
}

func (r *gormRepo) CreateFeature(ctx context.Context, f *models.Feature) error {
	return dberr.MapPGError(r.db.WithContext(ctx).Create(f).Error)
}

func (r *gormRepo) FindFeatureByKey(ctx context.Context, key string) (*models.Feature, error) {
	var f models.Feature
	err := r.db.WithContext(ctx).
		Where("LOWER(key) = ?", strings.ToLower(strings.TrimSpace(key))).
		First(&f).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *gormRepo) UpdateFeature(ctx context.Context, f *models.Feature) error {
	return r.db.WithContext(ctx).
		Model(&models.Feature{}).
		Where("key = ?", f.Key).
		Updates(map[string]any{
			"name":         f.Name,
			"description":  f.Description,
			"value_type":   f.ValueType,
			"category":     f.Category,
			"is_available": f.IsAvailable,
		}).Error
}

func (r *gormRepo) FeaturesExist(ctx context.Context, keys []string) (bool, error) {
	if len(keys) == 0 {
		return true, nil
	}
	unique := make(map[string]struct{}, len(keys))
	list := make([]string, 0, len(keys))
	for _, k := range keys {
		if _, seen := unique[k]; !seen {
			unique[k] = struct{}{}
			list = append(list, k)
		}
	}
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&models.Feature{}).
		Where("key IN ?", list).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count == int64(len(list)), nil
}

func (r *gormRepo) ListPlans(ctx context.Context, includePrivate, includeInactive bool) ([]models.Plan, error) {
	q := r.db.WithContext(ctx).
		Preload("Features.Feature").
		Order("price_monthly_inr ASC, created_at ASC")
	if !includePrivate {
		q = q.Where("is_public = ?", true)
	}
	if !includeInactive {
		q = q.Where("is_active = ?", true)
	}
	var plans []models.Plan
	err := q.Find(&plans).Error
	return plans, err
}

func (r *gormRepo) FindPlanByID(ctx context.Context, id uuid.UUID) (*models.Plan, error) {
	var p models.Plan
	err := r.db.WithContext(ctx).
		Preload("Features.Feature").
		Where("id = ?", id).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *gormRepo) FindPlanBySlug(ctx context.Context, slug string) (*models.Plan, error) {
	var p models.Plan
	err := r.db.WithContext(ctx).
		Preload("Features.Feature").
		Where("LOWER(slug) = ?", strings.ToLower(strings.TrimSpace(slug))).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *gormRepo) CreatePlan(ctx context.Context, p *models.Plan, features []models.PlanFeature) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(p).Error; err != nil {
			return dberr.MapPGError(err)
		}
		if len(features) > 0 {
			for i := range features {
				features[i].PlanID = p.ID
			}
			if err := tx.Create(&features).Error; err != nil {
				return dberr.MapPGError(err)
			}
		}
		return tx.Preload("Features.Feature").Where("id = ?", p.ID).First(p).Error
	})
}

func (r *gormRepo) UpdatePlan(ctx context.Context, p *models.Plan, replaceFeatures bool, features []models.PlanFeature) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Plan{}).
			Where("id = ?", p.ID).
			Updates(map[string]any{
				"name":              p.Name,
				"description":       p.Description,
				"badge":             p.Badge,
				"price_monthly_inr": p.PriceMonthlyINR,
				"price_annual_inr":  p.PriceAnnualINR,
				"is_public":         p.IsPublic,
				"is_active":         p.IsActive,
			}).Error; err != nil {
			return dberr.MapPGError(err)
		}

		if replaceFeatures {
			if err := tx.Where("plan_id = ?", p.ID).Delete(&models.PlanFeature{}).Error; err != nil {
				return err
			}
			if len(features) > 0 {
				for i := range features {
					features[i].PlanID = p.ID
				}
				if err := tx.Create(&features).Error; err != nil {
					return dberr.MapPGError(err)
				}
			}
		}
		return tx.Preload("Features.Feature").Where("id = ?", p.ID).First(p).Error
	})
}

func (r *gormRepo) DeletePlan(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Plan{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (r *gormRepo) CountUsersOnPlan(ctx context.Context, slug string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("LOWER(plan) = ?", strings.ToLower(strings.TrimSpace(slug))).
		Count(&count).Error
	return count, err
}

func (r *gormRepo) AssignUserPlan(ctx context.Context, userID uuid.UUID, slug string, expiresAt *time.Time) ([]string, error) {
	var tokenHashes []string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.User{}).
			Where("id = ?", userID).
			Updates(map[string]any{
				"plan":            strings.ToLower(strings.TrimSpace(slug)),
				"plan_expires_at": expiresAt,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return dberr.ErrNotFound
		}
		return tx.Model(&models.Session{}).
			Where("user_id = ? AND revoked_at IS NULL", userID).
			Pluck("token_hash", &tokenHashes).Error
	})
	if err != nil {
		return nil, err
	}
	return tokenHashes, nil
}
