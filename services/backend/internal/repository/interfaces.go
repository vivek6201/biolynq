package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
)

// UserRepository defines persistence operations for creator/end-user accounts.
type UserRepository interface {
	CreateWithProfile(ctx context.Context, user *models.User, profile *models.Profile) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
}

// ProfileRepository defines persistence operations for public creator profiles.
type ProfileRepository interface {
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (*models.Profile, error)
	FindPublicByUsername(ctx context.Context, username string) (*models.Profile, error)
	Update(ctx context.Context, profile *models.Profile) error
}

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
	Update(ctx context.Context, shortLink *models.ShortLink) error
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

// SessionRepository defines persistence operations for user sessions.
type SessionRepository interface {
	Create(ctx context.Context, session *models.Session) error
	FindByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error)
	Touch(ctx context.Context, id uuid.UUID, seenAt time.Time) error
	RevokeByTokenHash(ctx context.Context, tokenHash string, revokedAt time.Time) error
	RevokeAllByUser(ctx context.Context, userID uuid.UUID, revokedAt time.Time) ([]string, error)
}

// AdminRepository defines persistence operations for internal administrators.
type AdminRepository interface {
	FindByEmail(ctx context.Context, email string) (*models.Admin, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Admin, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID, at time.Time) error
}

// AdminSessionRepository defines persistence operations for admin sessions.
type AdminSessionRepository interface {
	Create(ctx context.Context, session *models.AdminSession) error
	FindByTokenHash(ctx context.Context, tokenHash string) (*models.AdminSession, error)
	Touch(ctx context.Context, id uuid.UUID, seenAt time.Time) error
	RevokeByTokenHash(ctx context.Context, tokenHash string, revokedAt time.Time) error
	RevokeAllByAdmin(ctx context.Context, adminID uuid.UUID, revokedAt time.Time) ([]string, error)
}
