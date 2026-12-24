package profile

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
)

// Repository defines persistence operations for public creator profiles.
type Repository interface {
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (*models.Profile, error)
	FindPublicByUsername(ctx context.Context, username string) (*models.Profile, error)
	Update(ctx context.Context, profile *models.Profile) error
}

type gormRepo struct {
	db *gorm.DB
}

// NewRepository returns a GORM-backed Profile Repository.
func NewRepository(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func (r *gormRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Profile{}).
		Where("LOWER(username) = ?", strings.ToLower(strings.TrimSpace(username))).
		Limit(1).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormRepo) FindByUserID(ctx context.Context, userID uuid.UUID) (*models.Profile, error) {
	var p models.Profile
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *gormRepo) FindPublicByUsername(ctx context.Context, username string) (*models.Profile, error) {
	var p models.Profile
	err := r.db.WithContext(ctx).
		Preload("BioLinks", func(tx *gorm.DB) *gorm.DB {
			return tx.Where("is_active = true").Order("position ASC, created_at ASC")
		}).
		Preload("BioLinks.ShortLink", "is_active = true").
		Where("LOWER(username) = ? AND is_published = true", strings.ToLower(strings.TrimSpace(username))).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *gormRepo) Update(ctx context.Context, p *models.Profile) error {
	err := r.db.WithContext(ctx).
		Model(p).
		Select("username", "display_name", "bio", "avatar_url", "theme_config", "is_published").
		Updates(p).Error
	return dberr.MapPGError(err)
}
