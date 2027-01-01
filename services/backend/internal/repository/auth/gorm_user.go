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

// SoftDeleteResult captures cache keys that must be purged after an account soft-delete.
type SoftDeleteResult struct {
	Username           string
	ShortCodes         []string
	RevokedTokenHashes []string
}

// SuspendedUser identifies a user account disabled by the unverified-account sweep.
type SuspendedUser struct {
	ID    uuid.UUID
	Email string
}

// SuspendedUnverifiedResult captures disabled users and their revoked session token hashes for cache eviction.
type SuspendedUnverifiedResult struct {
	Users              []SuspendedUser
	RevokedTokenHashes []string
}

// UserRepository defines persistence operations for creator/end-user accounts.
type UserRepository interface {
	CreateWithProfile(ctx context.Context, user *models.User, profile *models.Profile) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	UpdatePasswordHash(ctx context.Context, id uuid.UUID, passwordHash string) error
	MarkEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error
	SoftDeleteAccount(ctx context.Context, userID uuid.UUID, event *models.AccountDeletionEvent) (*SoftDeleteResult, error)
	SuspendUnverifiedBefore(ctx context.Context, cutoff, now time.Time) (*SuspendedUnverifiedResult, error)
}

type gormUserRepo struct {
	db *gorm.DB
}

// NewUserRepository returns a GORM-backed UserRepository.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &gormUserRepo{db: db}
}

func (r *gormUserRepo) CreateWithProfile(ctx context.Context, user *models.User, profile *models.Profile) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return dberr.MapPGError(err)
		}
		profile.UserID = user.ID
		if err := tx.Create(profile).Error; err != nil {
			return dberr.MapPGError(err)
		}
		user.Profile = profile
		return nil
	})
}

func (r *gormUserRepo) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Preload("Profile").
		Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(email))).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *gormUserRepo) UpdatePasswordHash(ctx context.Context, id uuid.UUID, passwordHash string) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Update("password_hash", passwordHash).Error
}

func (r *gormUserRepo) MarkEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ? AND email_verified_at IS NULL", id).
		Update("email_verified_at", verifiedAt).Error
}

func (r *gormUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Preload("Profile").
		Where("id = ?", id).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *gormUserRepo) SoftDeleteAccount(ctx context.Context, userID uuid.UUID, event *models.AccountDeletionEvent) (*SoftDeleteResult, error) {
	res := &SoftDeleteResult{}
	now := event.ConfirmedAt

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Where("id = ?", userID).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return dberr.ErrNotFound
			}
			return err
		}

		// Record explicit deletion confirmation audit row.
		if err := tx.Create(event).Error; err != nil {
			return err
		}

		// Lookup profile for username cache invalidation and bio link cleanup.
		var profile models.Profile
		if err := tx.Where("user_id = ?", userID).First(&profile).Error; err == nil {
			res.Username = profile.Username
			if err := tx.Where("profile_id = ?", profile.ID).Delete(&models.BioLink{}).Error; err != nil {
				return err
			}
			if err := tx.Delete(&profile).Error; err != nil {
				return err
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		// Collect active short link codes and soft-delete them.
		var codes []string
		if err := tx.Model(&models.ShortLink{}).
			Where("user_id = ?", userID).
			Pluck("code", &codes).Error; err != nil {
			return err
		}
		res.ShortCodes = codes
		if err := tx.Where("user_id = ?", userID).Delete(&models.ShortLink{}).Error; err != nil {
			return err
		}

		// Revoke all active sessions and collect their token hashes for Redis purge.
		var tokenHashes []string
		if err := tx.Model(&models.Session{}).
			Where("user_id = ? AND revoked_at IS NULL", userID).
			Pluck("token_hash", &tokenHashes).Error; err != nil {
			return err
		}
		res.RevokedTokenHashes = tokenHashes
		if err := tx.Model(&models.Session{}).
			Where("user_id = ? AND revoked_at IS NULL", userID).
			Update("revoked_at", now).Error; err != nil {
			return err
		}

		// Mark suspended and soft-delete user record.
		if err := tx.Model(&models.User{}).
			Where("id = ?", userID).
			Update("status", models.UserStatusSuspended).Error; err != nil {
			return err
		}
		return tx.Delete(&user).Error
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// SuspendUnverifiedBefore disables active accounts whose email has not been verified
// and that were created on or before cutoff, revoking all of their active sessions.
func (r *gormUserRepo) SuspendUnverifiedBefore(ctx context.Context, cutoff, now time.Time) (*SuspendedUnverifiedResult, error) {
	res := &SuspendedUnverifiedResult{}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var users []models.User
		if err := tx.Select("id", "email").
			Where("status = ? AND email_verified_at IS NULL AND created_at <= ?", models.UserStatusActive, cutoff).
			Find(&users).Error; err != nil {
			return err
		}
		if len(users) == 0 {
			return nil
		}

		ids := make([]uuid.UUID, 0, len(users))
		res.Users = make([]SuspendedUser, 0, len(users))
		for _, u := range users {
			ids = append(ids, u.ID)
			res.Users = append(res.Users, SuspendedUser{ID: u.ID, Email: u.Email})
		}

		if err := tx.Model(&models.User{}).
			Where("id IN ?", ids).
			Updates(map[string]any{
				"status":        models.UserStatusSuspended,
				"status_reason": "Email address was not verified within 12 hours of signing up.",
			}).Error; err != nil {
			return err
		}

		var tokenHashes []string
		if err := tx.Model(&models.Session{}).
			Where("user_id IN ? AND revoked_at IS NULL", ids).
			Pluck("token_hash", &tokenHashes).Error; err != nil {
			return err
		}
		res.RevokedTokenHashes = tokenHashes

		if len(tokenHashes) > 0 {
			if err := tx.Model(&models.Session{}).
				Where("user_id IN ? AND revoked_at IS NULL", ids).
				Update("revoked_at", now).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}
