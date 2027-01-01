package auth

import (
	"context"
	"regexp"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
)

const (
	defaultSessionTTL      = 7 * 24 * time.Hour
	maxConcurrentSessions  = 5
	emailVerifyTTL         = 15 * time.Minute
	emailVerifyCooldown    = 60 * time.Second
	emailVerifyMaxAttempts = 5
	emailVerifyTTLMinutes  = int(emailVerifyTTL / time.Minute)
	loginOTPTTL            = 10 * time.Minute
	loginOTPCooldown       = 60 * time.Second
	loginOTPMaxAttempts    = 5
	loginOTPTTLMinutes     = int(loginOTPTTL / time.Minute)
	resetPasswordTTL       = 15 * time.Minute
	resetPasswordCooldown  = 60 * time.Second
	resetPasswordMaxTries  = 5
	resetPasswordTTLMin    = int(resetPasswordTTL / time.Minute)
)

// CurrentTermsVersion is stamped on users.terms_version when they accept Terms & Privacy.
const CurrentTermsVersion = "2026-12-31"

var nonUsernameChars = regexp.MustCompile(`[^a-z0-9_-]+`)

// ClientMeta captures device/network context for session auditing.
type ClientMeta struct {
	DeviceID   string
	DeviceName string
	IPAddress  string
	UserAgent  string
}

// RegisterInput holds user registration fields.
type RegisterInput struct {
	Email         string `json:"email" validate:"required,email,max=255"`
	Password      string `json:"password" validate:"required,min=8,max=128"`
	Username      string `json:"username" validate:"required,username"`
	DisplayName   string `json:"display_name" validate:"omitempty,max=120"`
	AcceptedTerms bool   `json:"accepted_terms"`
}

// LoginInput holds user login credentials.
type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// AuthResult is returned on successful registration or login.
type AuthResult struct {
	User      *models.User
	RawToken  string
	ExpiresAt time.Time
}

// PlanResolver resolves a plan slug to its dynamic entitlement payload.
// Kept as an interface so billing/plan storage can be swapped freely.
type PlanResolver func(ctx context.Context, slug string) (any, error)

// UserPrincipal represents an authenticated creator/user on a request.
type UserPrincipal struct {
	UserID        uuid.UUID  `json:"user_id"`
	SessionID     uuid.UUID  `json:"session_id"`
	Email         string     `json:"email"`
	Username      string     `json:"username"`
	EmailVerified bool       `json:"email_verified"`
	Plan          string     `json:"plan"`
	PlanExpiresAt *time.Time `json:"plan_expires_at,omitempty"`
	Entitlements  any        `json:"entitlements,omitempty"`
	ExpiresAt     time.Time  `json:"expires_at"`
}

// DeleteAccountInput holds the user's explicit confirmation to soft-delete their account.
type DeleteAccountInput struct {
	Confirmation string `json:"confirmation" validate:"required"`
	Reason       string `json:"reason" validate:"required,min=3,max=500"`
}

// SessionInfo is the safe public representation of an active device session.
type SessionInfo struct {
	ID         uuid.UUID `json:"id"`
	DeviceID   string    `json:"device_id"`
	DeviceName string    `json:"device_name"`
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	LastLogin  time.Time `json:"last_login"`
	LastSeenAt time.Time `json:"last_seen_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	IsCurrent  bool      `json:"is_current"`
}

// ChangePasswordInput holds current and new passwords for an authenticated user.
type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=128"`
}
