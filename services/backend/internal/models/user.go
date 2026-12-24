package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserStatus represents the account state of a normal platform user.
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusSuspended UserStatus = "suspended"
)

// User represents a creator/end-user account.
// Public bio entities (links, forms, themes) attach to User.Profile.
type User struct {
	ID              uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email           string         `gorm:"type:varchar(255);uniqueIndex;not null"`
	PasswordHash    string         `gorm:"type:text;not null" json:"-"`
	Status          UserStatus     `gorm:"type:varchar(20);not null;default:'active';index"`
	EmailVerifiedAt *time.Time     `gorm:"type:timestamptz"`
	Profile         *Profile       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Sessions        []Session      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	ShortLinks      []ShortLink    `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	CreatedAt       time.Time      `gorm:"type:timestamptz;not null"`
	UpdatedAt       time.Time      `gorm:"type:timestamptz;not null"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// Session represents a persistent user login session (mirrored in Redis for hot-path auth).
// TokenHash stores the SHA-256 hex digest of the raw opaque session token, never the raw token.
type Session struct {
	ID         uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID     uuid.UUID  `gorm:"type:uuid;index;not null"`
	TokenHash  string     `gorm:"type:varchar(64);uniqueIndex;not null" json:"-"`
	DeviceID   string     `gorm:"type:varchar(64);index;not null;default:''"`
	DeviceName string     `gorm:"type:varchar(120);not null;default:''"`
	IPAddress  string     `gorm:"type:varchar(45);not null;default:''"`
	UserAgent  string     `gorm:"type:text;not null;default:''"`
	LastLogin  time.Time  `gorm:"type:timestamptz;not null"`
	LastSeenAt time.Time  `gorm:"type:timestamptz;not null"`
	ExpiresAt  time.Time  `gorm:"type:timestamptz;index;not null"`
	RevokedAt  *time.Time `gorm:"type:timestamptz"`
	CreatedAt  time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt  time.Time  `gorm:"type:timestamptz;not null"`
}
