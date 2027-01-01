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

// UserPlan represents the default subscription tier slugs.
// Custom/enterprise plans can use any slug defined in the plans table.
type UserPlan = string

const (
	UserPlanFree  UserPlan = "free"
	UserPlanBasic UserPlan = "basic"
	UserPlanPro   UserPlan = "pro"
)

// User represents a creator/end-user account.
// Public bio entities (links, forms, themes) attach to User.Profile.
type User struct {
	ID              uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Email           string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	PasswordHash    string         `gorm:"type:text;not null" json:"-"`
	Status          UserStatus     `gorm:"type:varchar(20);not null;default:'active';index" json:"status"`
	StatusReason    string         `gorm:"type:varchar(500)" json:"status_reason,omitempty"`
	Plan            string         `gorm:"type:varchar(64);not null;default:'free';index" json:"plan"`
	PlanExpiresAt   *time.Time     `gorm:"type:timestamptz" json:"plan_expires_at"`
	EmailVerifiedAt *time.Time     `gorm:"type:timestamptz" json:"email_verified_at"`
	TermsAcceptedAt *time.Time     `gorm:"type:timestamptz" json:"terms_accepted_at"`
	TermsVersion    string         `gorm:"type:varchar(32);not null;default:''" json:"terms_version"`
	Profile         *Profile       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"profile,omitempty"`
	Sessions        []Session      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"sessions,omitempty"`
	ShortLinks      []ShortLink    `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"short_links,omitempty"`
	CreatedAt       time.Time      `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// EffectivePlan returns the user's active plan slug, falling back to "free" when unset or expired.
func (u *User) EffectivePlan() string {
	if u == nil || u.Plan == "" {
		return UserPlanFree
	}
	if u.Plan != UserPlanFree && u.PlanExpiresAt != nil && !u.PlanExpiresAt.After(time.Now().UTC()) {
		return UserPlanFree
	}
	return u.Plan
}

// Session represents a persistent user login session (mirrored in Redis for hot-path auth).
// TokenHash stores the SHA-256 hex digest of the raw opaque session token, never the raw token.
type Session struct {
	ID         uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID     uuid.UUID  `gorm:"type:uuid;index;not null" json:"user_id"`
	TokenHash  string     `gorm:"type:varchar(64);uniqueIndex;not null" json:"-"`
	DeviceID   string     `gorm:"type:varchar(64);index;not null;default:''" json:"device_id"`
	DeviceName string     `gorm:"type:varchar(120);not null;default:''" json:"device_name"`
	IPAddress  string     `gorm:"type:varchar(45);not null;default:''" json:"ip_address"`
	UserAgent  string     `gorm:"type:text;not null;default:''" json:"user_agent"`
	LastLogin  time.Time  `gorm:"type:timestamptz;not null" json:"last_login"`
	LastSeenAt time.Time  `gorm:"type:timestamptz;not null" json:"last_seen_at"`
	ExpiresAt  time.Time  `gorm:"type:timestamptz;index;not null" json:"expires_at"`
	RevokedAt  *time.Time `gorm:"type:timestamptz" json:"revoked_at"`
	CreatedAt  time.Time  `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"type:timestamptz;not null" json:"updated_at"`
}

// OAuthAccount links an external OAuth identity (e.g. Google, GitHub) to a BioLynq User.
type OAuthAccount struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID         uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	Provider       string    `gorm:"type:varchar(32);not null;uniqueIndex:idx_oauth_provider_uid,priority:1" json:"provider"`
	ProviderUserID string    `gorm:"type:varchar(191);not null;uniqueIndex:idx_oauth_provider_uid,priority:2" json:"provider_user_id"`
	Email          string    `gorm:"type:varchar(255);not null;default:''" json:"email"`
	CreatedAt      time.Time `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt      time.Time `gorm:"type:timestamptz;not null" json:"updated_at"`
}

// AccountDeletionEvent records explicit user confirmation when soft-deleting an account.
type AccountDeletionEvent struct {
	ID                 uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID             uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	ConfirmationMethod string    `gorm:"type:varchar(32);not null;default:'typed_delete'" json:"confirmation_method"`
	Reason             string    `gorm:"type:varchar(500);not null;default:''" json:"reason"`
	IPAddress          string    `gorm:"type:varchar(45);not null;default:''" json:"ip_address"`
	UserAgent          string    `gorm:"type:text;not null;default:''" json:"user_agent"`
	ConfirmedAt        time.Time `gorm:"type:timestamptz;not null" json:"confirmed_at"`
}
