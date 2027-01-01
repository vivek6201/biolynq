package profile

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

// PublishedProfileEntry is a minimal projection for sitemap generation.
type PublishedProfileEntry struct {
	Username  string    `json:"username"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Repository defines persistence operations for public creator profiles.
type Repository interface {
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (*models.Profile, error)
	FindPublicByUsername(ctx context.Context, username string) (*models.Profile, error)
	ListPublishedUsernames(ctx context.Context, limit int) ([]PublishedProfileEntry, error)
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
		Joins("JOIN users ON users.id = profiles.user_id AND users.status = ? AND users.deleted_at IS NULL", models.UserStatusActive).
		Preload("BioLinks", func(tx *gorm.DB) *gorm.DB {
			return tx.Where("is_active = true").Order("position ASC, created_at ASC")
		}).
		Preload("BioLinks.ShortLink", "is_active = true").
		Where("LOWER(profiles.username) = ? AND profiles.is_published = true", strings.ToLower(strings.TrimSpace(username))).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *gormRepo) ListPublishedUsernames(ctx context.Context, limit int) ([]PublishedProfileEntry, error) {
	if limit <= 0 || limit > 50000 {
		limit = 5000
	}
	var entries []PublishedProfileEntry
	err := r.db.WithContext(ctx).
		Model(&models.Profile{}).
		Select("profiles.username, profiles.updated_at").
		Joins("JOIN users ON users.id = profiles.user_id AND users.status = ? AND users.deleted_at IS NULL", models.UserStatusActive).
		Where("profiles.is_published = true AND profiles.deleted_at IS NULL").
		Order("profiles.updated_at DESC").
		Limit(limit).
		Find(&entries).Error
	return entries, err
}

func (r *gormRepo) Update(ctx context.Context, p *models.Profile) error {
	err := r.db.WithContext(ctx).
		Model(p).
		Select("username", "display_name", "bio", "avatar_url", "theme_config", "is_published").
		Updates(p).Error
	return dberr.MapPGError(err)
}
