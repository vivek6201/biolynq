package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/models"
)

type gormBioLinkRepo struct {
	db *gorm.DB
}

// NewBioLinkRepository returns a GORM-backed BioLinkRepository.
func NewBioLinkRepository(db *gorm.DB) BioLinkRepository {
	return &gormBioLinkRepo{db: db}
}

func (r *gormBioLinkRepo) ListByProfileID(ctx context.Context, profileID uuid.UUID) ([]models.BioLink, error) {
	var links []models.BioLink
	err := r.db.WithContext(ctx).
		Preload("ShortLink").
		Where("profile_id = ?", profileID).
		Order("position ASC, created_at ASC").
		Find(&links).Error
	return links, err
}

func (r *gormBioLinkRepo) CountByProfileID(ctx context.Context, profileID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.BioLink{}).
		Where("profile_id = ?", profileID).
		Count(&count).Error
	return count, err
}

func (r *gormBioLinkRepo) FindByIDAndProfile(ctx context.Context, id, profileID uuid.UUID) (*models.BioLink, error) {
	var link models.BioLink
	err := r.db.WithContext(ctx).
		Preload("ShortLink").
		Where("id = ? AND profile_id = ?", id, profileID).
		First(&link).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &link, nil
}

func (r *gormBioLinkRepo) FindActiveTargetByID(ctx context.Context, id uuid.UUID) (*BioLinkTarget, error) {
	var target BioLinkTarget
	err := r.db.WithContext(ctx).
		Table("bio_links").
		Select("bio_links.id AS link_id, profiles.user_id AS owner_user_id, bio_links.url, bio_links.is_active").
		Joins("JOIN profiles ON profiles.id = bio_links.profile_id AND profiles.deleted_at IS NULL").
		Where("bio_links.id = ? AND bio_links.is_active = true AND bio_links.deleted_at IS NULL", id).
		Take(&target).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &target, nil
}

func (r *gormBioLinkRepo) Create(ctx context.Context, link *models.BioLink) error {
	return mapPGError(r.db.WithContext(ctx).Create(link).Error)
}

func (r *gormBioLinkRepo) CreateWithShortLink(ctx context.Context, link *models.BioLink, shortLink *models.ShortLink) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(shortLink).Error; err != nil {
			return mapPGError(err)
		}
		link.ShortLinkID = &shortLink.ID
		if err := tx.Create(link).Error; err != nil {
			return mapPGError(err)
		}
		link.ShortLink = shortLink
		return nil
	})
}

func (r *gormBioLinkRepo) Update(ctx context.Context, link *models.BioLink) error {
	err := r.db.WithContext(ctx).
		Model(link).
		Select("title", "url", "position", "is_active", "deep_link_config", "short_link_id").
		Updates(link).Error
	if err != nil {
		return mapPGError(err)
	}
	return nil
}

func (r *gormBioLinkRepo) Delete(ctx context.Context, id, profileID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND profile_id = ?", id, profileID).
		Delete(&models.BioLink{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormBioLinkRepo) Reorder(ctx context.Context, profileID uuid.UUID, orderedIDs []uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for idx, id := range orderedIDs {
			res := tx.Model(&models.BioLink{}).
				Where("id = ? AND profile_id = ?", id, profileID).
				Update("position", idx)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return ErrNotFound
			}
		}
		return nil
	})
}

type gormShortLinkRepo struct {
	db *gorm.DB
}

// NewShortLinkRepository returns a GORM-backed ShortLinkRepository.
func NewShortLinkRepository(db *gorm.DB) ShortLinkRepository {
	return &gormShortLinkRepo{db: db}
}

func (r *gormShortLinkRepo) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Unscoped().
		Model(&models.ShortLink{}).
		Where("LOWER(code) = ?", strings.ToLower(strings.TrimSpace(code))).
		Limit(1).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormShortLinkRepo) ListByUserID(ctx context.Context, userID uuid.UUID) ([]models.ShortLink, error) {
	var links []models.ShortLink
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&links).Error
	return links, err
}

func (r *gormShortLinkRepo) FindByIDAndUser(ctx context.Context, id, userID uuid.UUID) (*models.ShortLink, error) {
	var link models.ShortLink
	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&link).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &link, nil
}

func (r *gormShortLinkRepo) FindByCode(ctx context.Context, code string) (*models.ShortLink, error) {
	var link models.ShortLink
	err := r.db.WithContext(ctx).
		Where("LOWER(code) = ?", strings.ToLower(strings.TrimSpace(code))).
		First(&link).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &link, nil
}

func (r *gormShortLinkRepo) Create(ctx context.Context, shortLink *models.ShortLink) error {
	return mapPGError(r.db.WithContext(ctx).Create(shortLink).Error)
}

func (r *gormShortLinkRepo) Update(ctx context.Context, shortLink *models.ShortLink) error {
	err := r.db.WithContext(ctx).
		Model(shortLink).
		Select("target_url", "is_active", "deep_link_config", "expires_at").
		Updates(shortLink).Error
	if err != nil {
		return mapPGError(err)
	}
	return nil
}

func (r *gormShortLinkRepo) Delete(ctx context.Context, id, userID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&models.ShortLink{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
