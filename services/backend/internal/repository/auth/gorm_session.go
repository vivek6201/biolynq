package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
)

// SessionRepository defines persistence operations for user sessions.
type SessionRepository interface {
	Create(ctx context.Context, session *models.Session) error
	FindByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error)
	ListActiveByUser(ctx context.Context, userID uuid.UUID, now time.Time) ([]models.Session, error)
	Touch(ctx context.Context, id uuid.UUID, seenAt time.Time) error
	RevokeByTokenHash(ctx context.Context, tokenHash string, revokedAt time.Time) error
	RevokeByIDAndUser(ctx context.Context, id, userID uuid.UUID, revokedAt time.Time) (string, error)
	RevokeAllByUser(ctx context.Context, userID uuid.UUID, revokedAt time.Time) ([]string, error)
	RevokeAllExceptByUser(ctx context.Context, userID, keepSessionID uuid.UUID, revokedAt time.Time) ([]string, error)
}

type gormSessionRepo struct {
	db *gorm.DB
}

// NewSessionRepository returns a GORM-backed SessionRepository.
func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &gormSessionRepo{db: db}
}

func (r *gormSessionRepo) Create(ctx context.Context, session *models.Session) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *gormSessionRepo) FindByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error) {
	var sess models.Session
	err := r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).First(&sess).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &sess, nil
}

func (r *gormSessionRepo) ListActiveByUser(ctx context.Context, userID uuid.UUID, now time.Time) ([]models.Session, error) {
	var sessions []models.Session
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, now).
		Order("last_seen_at DESC").
		Find(&sessions).Error
	return sessions, err
}

func (r *gormSessionRepo) RevokeByIDAndUser(ctx context.Context, id, userID uuid.UUID, revokedAt time.Time) (string, error) {
	var tokenHash string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sess models.Session
		if err := tx.Where("id = ? AND user_id = ? AND revoked_at IS NULL", id, userID).
			First(&sess).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return dberr.ErrNotFound
			}
			return err
		}
		if err := tx.Model(&models.Session{}).
			Where("id = ? AND user_id = ? AND revoked_at IS NULL", id, userID).
			Update("revoked_at", revokedAt).Error; err != nil {
			return err
		}
		tokenHash = sess.TokenHash
		return nil
	})
	return tokenHash, err
}

func (r *gormSessionRepo) RevokeAllExceptByUser(ctx context.Context, userID, keepSessionID uuid.UUID, revokedAt time.Time) ([]string, error) {
	var hashes []string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Session{}).
			Where("user_id = ? AND id <> ? AND revoked_at IS NULL", userID, keepSessionID).
			Pluck("token_hash", &hashes).Error; err != nil {
			return err
		}
		if len(hashes) == 0 {
			return nil
		}
		return tx.Model(&models.Session{}).
			Where("user_id = ? AND id <> ? AND revoked_at IS NULL", userID, keepSessionID).
			Update("revoked_at", revokedAt).Error
	})
	return hashes, err
}

func (r *gormSessionRepo) Touch(ctx context.Context, id uuid.UUID, seenAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&models.Session{}).
		Where("id = ?", id).
		Update("last_seen_at", seenAt).Error
}

func (r *gormSessionRepo) RevokeByTokenHash(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&models.Session{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).
		Update("revoked_at", revokedAt).Error
}

func (r *gormSessionRepo) RevokeAllByUser(ctx context.Context, userID uuid.UUID, revokedAt time.Time) ([]string, error) {
	var hashes []string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Session{}).
			Where("user_id = ? AND revoked_at IS NULL", userID).
			Pluck("token_hash", &hashes).Error; err != nil {
			return err
		}
		if len(hashes) == 0 {
			return nil
		}
		return tx.Model(&models.Session{}).
			Where("user_id = ? AND revoked_at IS NULL", userID).
			Update("revoked_at", revokedAt).Error
	})
	return hashes, err
}
