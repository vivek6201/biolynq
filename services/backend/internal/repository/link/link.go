package link

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
)

// BioLinkTarget holds the minimal projection needed for fast bio-link redirects and telemetry.
type BioLinkTarget struct {
	LinkID      uuid.UUID
	OwnerUserID uuid.UUID
	URL         string
	IsActive    bool
}

// BioLinkRepository defines persistence operations for creator bio links.
type BioLinkRepository interface {
	ListByProfileID(ctx context.Context, profileID uuid.UUID) ([]models.BioLink, error)
	CountByProfileID(ctx context.Context, profileID uuid.UUID) (int64, error)
	FindByIDAndProfile(ctx context.Context, id, profileID uuid.UUID) (*models.BioLink, error)
	FindActiveTargetByID(ctx context.Context, id uuid.UUID) (*BioLinkTarget, error)
	Create(ctx context.Context, link *models.BioLink) error
	CreateWithShortLink(ctx context.Context, link *models.BioLink, shortLink *models.ShortLink) error
	CreateWithShortLinkLimit(ctx context.Context, link *models.BioLink, shortLink *models.ShortLink, maxActive int) error
	Update(ctx context.Context, link *models.BioLink) error
	Delete(ctx context.Context, id, profileID uuid.UUID) error
	Reorder(ctx context.Context, profileID uuid.UUID, orderedIDs []uuid.UUID) error
}

// ShortLinkRepository defines persistence operations for shortened URLs.
type ShortLinkRepository interface {
	ExistsByCode(ctx context.Context, code string) (bool, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]models.ShortLink, error)
	FindByIDAndUser(ctx context.Context, id, userID uuid.UUID) (*models.ShortLink, error)
	FindByCode(ctx context.Context, code string) (*models.ShortLink, error)
	Create(ctx context.Context, shortLink *models.ShortLink) error
	CreateWithActiveLimit(ctx context.Context, shortLink *models.ShortLink, maxActive int) error
	Update(ctx context.Context, shortLink *models.ShortLink) error
	UpdateWithActiveLimit(ctx context.Context, shortLink *models.ShortLink, maxActive int) error
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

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
		Order("is_pinned DESC, position ASC, created_at ASC").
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
	var l models.BioLink
	err := r.db.WithContext(ctx).
		Preload("ShortLink").
		Where("id = ? AND profile_id = ?", id, profileID).
		First(&l).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *gormBioLinkRepo) FindActiveTargetByID(ctx context.Context, id uuid.UUID) (*BioLinkTarget, error) {
	var target BioLinkTarget
	err := r.db.WithContext(ctx).
		Table("bio_links").
		Select("bio_links.id AS link_id, profiles.user_id AS owner_user_id, bio_links.url, bio_links.is_active").
		Joins("JOIN profiles ON profiles.id = bio_links.profile_id AND profiles.deleted_at IS NULL").
		Joins("JOIN users ON users.id = profiles.user_id AND users.status = ? AND users.deleted_at IS NULL", models.UserStatusActive).
		Where("bio_links.id = ? AND bio_links.is_active = true AND bio_links.deleted_at IS NULL", id).
		Take(&target).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &target, nil
}

func (r *gormBioLinkRepo) Create(ctx context.Context, l *models.BioLink) error {
	return dberr.MapPGError(r.db.WithContext(ctx).Create(l).Error)
}

func (r *gormBioLinkRepo) CreateWithShortLink(ctx context.Context, l *models.BioLink, shortLink *models.ShortLink) error {
	return r.CreateWithShortLinkLimit(ctx, l, shortLink, -1)
}

func (r *gormBioLinkRepo) CreateWithShortLinkLimit(ctx context.Context, l *models.BioLink, shortLink *models.ShortLink, maxActive int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := enforceShortLinkLimitTx(tx, shortLink.UserID, maxActive); err != nil {
			return err
		}
		if err := tx.Create(shortLink).Error; err != nil {
			return dberr.MapPGError(err)
		}
		l.ShortLinkID = &shortLink.ID
		if err := tx.Create(l).Error; err != nil {
			return dberr.MapPGError(err)
		}
		l.ShortLink = shortLink
		return nil
	})
}

func (r *gormBioLinkRepo) Update(ctx context.Context, l *models.BioLink) error {
	err := r.db.WithContext(ctx).
		Model(l).
		Select("title", "url", "thumbnail_url", "position", "is_active", "is_pinned", "deep_link_config", "short_link_id").
		Updates(l).Error
	return dberr.MapPGError(err)
}

func (r *gormBioLinkRepo) Delete(ctx context.Context, id, profileID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND profile_id = ?", id, profileID).
		Delete(&models.BioLink{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (r *gormBioLinkRepo) Reorder(ctx context.Context, profileID uuid.UUID, orderedIDs []uuid.UUID) error {
	if len(orderedIDs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		caseExpr := "CASE id"
		args := make([]any, 0, len(orderedIDs)*2+1)
		for idx, id := range orderedIDs {
			caseExpr += " WHEN ? THEN ?::int"
			args = append(args, id, idx)
		}
		caseExpr += " END"

		res := tx.Model(&models.BioLink{}).
			Where("profile_id = ? AND id IN ?", profileID, orderedIDs).
			Update("position", gorm.Expr(caseExpr, args...))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != int64(len(orderedIDs)) {
			return dberr.ErrNotFound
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
	var l models.ShortLink
	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&l).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *gormShortLinkRepo) FindByCode(ctx context.Context, code string) (*models.ShortLink, error) {
	var l models.ShortLink
	err := r.db.WithContext(ctx).
		Joins("JOIN users ON users.id = short_links.user_id AND users.status = ? AND users.deleted_at IS NULL", models.UserStatusActive).
		Where("LOWER(short_links.code) = ?", strings.ToLower(strings.TrimSpace(code))).
		First(&l).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *gormShortLinkRepo) Create(ctx context.Context, shortLink *models.ShortLink) error {
	return dberr.MapPGError(r.db.WithContext(ctx).Create(shortLink).Error)
}

// CreateWithActiveLimit atomically enforces maxActive active short links per user using a
// transaction-scoped advisory lock, eliminating TOCTOU races on concurrent creates.
func (r *gormShortLinkRepo) CreateWithActiveLimit(ctx context.Context, shortLink *models.ShortLink, maxActive int) error {
	if maxActive < 0 {
		return r.Create(ctx, shortLink)
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := enforceShortLinkLimitTx(tx, shortLink.UserID, maxActive); err != nil {
			return err
		}
		return dberr.MapPGError(tx.Create(shortLink).Error)
	})
}

// UpdateWithActiveLimit atomically enforces maxActive when re-enabling a paused short link.
func (r *gormShortLinkRepo) UpdateWithActiveLimit(ctx context.Context, shortLink *models.ShortLink, maxActive int) error {
	if maxActive < 0 {
		return r.Update(ctx, shortLink)
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := enforceShortLinkLimitTx(tx, shortLink.UserID, maxActive); err != nil {
			return err
		}
		return dberr.MapPGError(tx.Model(shortLink).
			Select("target_url", "is_active", "deep_link_config", "expires_at").
			Updates(shortLink).Error)
	})
}

func enforceShortLinkLimitTx(tx *gorm.DB, userID uuid.UUID, maxActive int) error {
	if maxActive < 0 {
		return nil
	}
	lockKey := "short_links:" + userID.String()
	if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", lockKey).Error; err != nil {
		return err
	}
	var activeCount int64
	if err := tx.Model(&models.ShortLink{}).
		Where("user_id = ? AND is_active = true AND deleted_at IS NULL", userID).
		Count(&activeCount).Error; err != nil {
		return err
	}
	if activeCount >= int64(maxActive) {
		return fmt.Errorf("%w: maximum of %d active short links reached", shared.ErrPlanLimitReached, maxActive)
	}
	return nil
}

func (r *gormShortLinkRepo) Update(ctx context.Context, shortLink *models.ShortLink) error {
	err := r.db.WithContext(ctx).
		Model(shortLink).
		Select("target_url", "is_active", "deep_link_config", "expires_at").
		Updates(shortLink).Error
	return dberr.MapPGError(err)
}

func (r *gormShortLinkRepo) Delete(ctx context.Context, id, userID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&models.ShortLink{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return dberr.ErrNotFound
	}
	return nil
}
