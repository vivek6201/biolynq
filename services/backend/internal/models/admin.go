package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AdminRole defines the privilege level of an internal platform administrator.
type AdminRole string

const (
	AdminRoleViewer     AdminRole = "viewer"
	AdminRoleModerator  AdminRole = "moderator"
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
	ID                 uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Email              string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Name               string         `gorm:"type:varchar(120);not null" json:"name"`
	PasswordHash       string         `gorm:"type:text;not null" json:"-"`
	MustChangePassword bool           `gorm:"not null;default:false" json:"must_change_password"`
	Role               AdminRole      `gorm:"type:varchar(20);not null;default:'admin';index" json:"role"`
	Status             AdminStatus    `gorm:"type:varchar(20);not null;default:'active';index" json:"status"`
	LastLoginAt        *time.Time     `gorm:"type:timestamptz" json:"last_login_at"`
	Sessions           []AdminSession `gorm:"foreignKey:AdminID;constraint:OnDelete:CASCADE" json:"sessions,omitempty"`
	CreatedAt          time.Time      `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

// AdminSession represents a persistent login session for an internal administrator.
// TokenHash stores the SHA-256 hex digest of the raw opaque admin session token.
type AdminSession struct {
	ID         uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	AdminID    uuid.UUID  `gorm:"type:uuid;index;not null" json:"admin_id"`
	TokenHash  string     `gorm:"type:varchar(64);uniqueIndex;not null" json:"-"`
	DeviceID   string     `gorm:"type:varchar(64);index;not null;default:''" json:"device_id"`
	DeviceName string     `gorm:"type:varchar(120);not null;default:''" json:"device_name"`
	IPAddress  string     `gorm:"type:varchar(45);not null;default:''" json:"ip_address"`
	UserAgent  string     `gorm:"type:text;not null;default:''" json:"user_agent"`
	LastLogin  time.Time  `gorm:"type:timestamptz;not null" json:"last_login"`
	LastSeenAt time.Time  `gorm:"type:timestamptz;not null" json:"last_seen_at"`
	ExpiresAt  time.Time  `gorm:"type:timestamptz;index;not null" json:"expires_at"`
	Revoked    bool       `gorm:"not null;default:false;index" json:"revoked"`
	RevokedAt  *time.Time `gorm:"type:timestamptz" json:"revoked_at"`
	CreatedAt  time.Time  `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"type:timestamptz;not null" json:"updated_at"`
}

// AdminAuditLog records privileged actions performed by internal administrators.
type AdminAuditLog struct {
	ID         uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	AdminID    uuid.UUID       `gorm:"type:uuid;index;not null" json:"admin_id"`
	AdminEmail string          `gorm:"type:varchar(255);not null;default:''" json:"admin_email"`
	Action     string          `gorm:"type:varchar(64);index;not null" json:"action"`
	TargetType string          `gorm:"type:varchar(32);index;not null" json:"target_type"`
	TargetID   string          `gorm:"type:varchar(64);index;not null" json:"target_id"`
	Metadata   json.RawMessage `gorm:"type:jsonb;not null;default:'{}'" json:"metadata"`
	IPAddress  string          `gorm:"type:varchar(45);not null;default:''" json:"ip_address"`
	CreatedAt  time.Time       `gorm:"type:timestamptz;index;not null" json:"created_at"`
}
