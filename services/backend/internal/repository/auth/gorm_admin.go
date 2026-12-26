package auth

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

// AdminRepository defines persistence operations for internal administrators.
type AdminRepository interface {
	FindByEmail(ctx context.Context, email string) (*models.Admin, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Admin, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID, at time.Time) error
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error
}

// AdminSessionRepository defines persistence operations for admin sessions.
type AdminSessionRepository interface {
	Create(ctx context.Context, session *models.AdminSession) error
	FindByTokenHash(ctx context.Context, tokenHash string) (*models.AdminSession, error)
	Touch(ctx context.Context, id uuid.UUID, seenAt time.Time) error
	RevokeByTokenHash(ctx context.Context, tokenHash string, revokedAt time.Time) error
	RevokeAllByAdmin(ctx context.Context, adminID uuid.UUID, revokedAt time.Time) ([]string, error)
}

type gormAdminRepo struct {
	db *gorm.DB
}

// NewAdminRepository returns a GORM-backed AdminRepository.
func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &gormAdminRepo{db: db}
}

func (r *gormAdminRepo) FindByEmail(ctx context.Context, email string) (*models.Admin, error) {
	var admin models.Admin
	err := r.db.WithContext(ctx).
		Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(email))).
		First(&admin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *gormAdminRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.Admin, error) {
	var admin models.Admin
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&admin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *gormAdminRepo) UpdateLastLogin(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.db.WithContext(ctx).
		Model(&models.Admin{}).
		Where("id = ?", id).
		Update("last_login_at", at).Error
}

func (r *gormAdminRepo) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	return r.db.WithContext(ctx).
		Model(&models.Admin{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"password_hash":        passwordHash,
			"must_change_password": false,
		}).Error
}

type gormAdminSessionRepo struct {
	db *gorm.DB
}

// NewAdminSessionRepository returns a GORM-backed AdminSessionRepository.
func NewAdminSessionRepository(db *gorm.DB) AdminSessionRepository {
	return &gormAdminSessionRepo{db: db}
}

func (r *gormAdminSessionRepo) Create(ctx context.Context, session *models.AdminSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *gormAdminSessionRepo) FindByTokenHash(ctx context.Context, tokenHash string) (*models.AdminSession, error) {
	var sess models.AdminSession
	err := r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).First(&sess).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &sess, nil
}

func (r *gormAdminSessionRepo) Touch(ctx context.Context, id uuid.UUID, seenAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&models.AdminSession{}).
		Where("id = ?", id).
		Update("last_seen_at", seenAt).Error
}

func (r *gormAdminSessionRepo) RevokeByTokenHash(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&models.AdminSession{}).
		Where("token_hash = ? AND revoked = false", tokenHash).
		Updates(map[string]any{
			"revoked":    true,
			"revoked_at": revokedAt,
		}).Error
}

func (r *gormAdminSessionRepo) RevokeAllByAdmin(ctx context.Context, adminID uuid.UUID, revokedAt time.Time) ([]string, error) {
	var hashes []string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.AdminSession{}).
			Where("admin_id = ? AND revoked = false", adminID).
			Pluck("token_hash", &hashes).Error; err != nil {
			return err
		}
		if len(hashes) == 0 {
			return nil
		}
		return tx.Model(&models.AdminSession{}).
			Where("admin_id = ? AND revoked = false", adminID).
			Updates(map[string]any{
				"revoked":    true,
				"revoked_at": revokedAt,
			}).Error
	})
	return hashes, err
}
