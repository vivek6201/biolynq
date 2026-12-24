package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AdminRole defines the privilege level of an internal platform administrator.
type AdminRole string

const (
	AdminRoleAdmin      AdminRole = "admin"
	AdminRoleSuperAdmin AdminRole = "super_admin"
)

// AdminStatus represents the account state of an administrator.
type AdminStatus string

const (
	AdminStatusActive    AdminStatus = "active"
	AdminStatusSuspended AdminStatus = "suspended"
)

// Admin represents an isolated internal operator account for apps/admin.
type Admin struct {
	ID           uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email        string         `gorm:"type:varchar(255);uniqueIndex;not null"`
	Name         string         `gorm:"type:varchar(120);not null"`
	PasswordHash string         `gorm:"type:text;not null" json:"-"`
	Role         AdminRole      `gorm:"type:varchar(20);not null;default:'admin';index"`
	Status       AdminStatus    `gorm:"type:varchar(20);not null;default:'active';index"`
	LastLoginAt  *time.Time     `gorm:"type:timestamptz"`
	Sessions     []AdminSession `gorm:"foreignKey:AdminID;constraint:OnDelete:CASCADE"`
	CreatedAt    time.Time      `gorm:"type:timestamptz;not null"`
	UpdatedAt    time.Time      `gorm:"type:timestamptz;not null"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// AdminSession represents a persistent login session for an internal administrator.
// TokenHash stores the SHA-256 hex digest of the raw opaque admin session token.
type AdminSession struct {
	ID         uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	AdminID    uuid.UUID  `gorm:"type:uuid;index;not null"`
	TokenHash  string     `gorm:"type:varchar(64);uniqueIndex;not null" json:"-"`
	DeviceID   string     `gorm:"type:varchar(64);index;not null;default:''"`
	DeviceName string     `gorm:"type:varchar(120);not null;default:''"`
	IPAddress  string     `gorm:"type:varchar(45);not null;default:''"`
	UserAgent  string     `gorm:"type:text;not null;default:''"`
	LastLogin  time.Time  `gorm:"type:timestamptz;not null"`
	LastSeenAt time.Time  `gorm:"type:timestamptz;not null"`
	ExpiresAt  time.Time  `gorm:"type:timestamptz;index;not null"`
	Revoked    bool       `gorm:"not null;default:false;index"`
	RevokedAt  *time.Time `gorm:"type:timestamptz"`
	CreatedAt  time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt  time.Time  `gorm:"type:timestamptz;not null"`
}
