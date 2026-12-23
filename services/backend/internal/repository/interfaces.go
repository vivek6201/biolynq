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
