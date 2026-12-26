package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

const (
	defaultAdminSessionTTL = 12 * time.Hour
	adminSessionCacheTTL   = 5 * time.Minute
)

// AdminPrincipal represents an authenticated internal administrator.
type AdminPrincipal struct {
	AdminID            uuid.UUID        `json:"admin_id"`
	SessionID          uuid.UUID        `json:"session_id"`
	Email              string           `json:"email"`
	Name               string           `json:"name"`
	Role               models.AdminRole `json:"role"`
	MustChangePassword bool             `json:"must_change_password"`
	ExpiresAt          time.Time        `json:"expires_at"`
}

// AdminChangePasswordInput holds the payload for changing an admin's password.
type AdminChangePasswordInput struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=128"`
}

// AdminAuthResult is returned on successful admin login.
type AdminAuthResult struct {
	Admin     *models.Admin
	RawToken  string
	ExpiresAt time.Time
}

// AdminAuthService orchestrates isolated authentication for internal admins.
type AdminAuthService struct {
	admins     authrepo.AdminRepository
	sessions   authrepo.AdminSessionRepository
	cache      cache.Store
	keys       cache.Keys
	sessionTTL time.Duration
}

// NewAdminAuthService constructs an AdminAuthService.
func NewAdminAuthService(
	admins authrepo.AdminRepository,
	sessions authrepo.AdminSessionRepository,
	store cache.Store,
) *AdminAuthService {
	return &AdminAuthService{
		admins:     admins,
		sessions:   sessions,
		cache:      store,
		sessionTTL: defaultAdminSessionTTL,
	}
}

// Login verifies admin credentials and creates an isolated admin session.
func (s *AdminAuthService) Login(ctx context.Context, in LoginInput, meta ClientMeta) (*AdminAuthResult, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, shared.ErrInvalidCredentials
	}

	admin, err := s.admins.FindByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrInvalidCredentials
		}
		return nil, err
	}

	ok, err := VerifyPassword(in.Password, admin.PasswordHash)
	if err != nil || !ok {
		return nil, shared.ErrInvalidCredentials
	}
	if admin.Status != models.AdminStatusActive {
		return nil, shared.ErrAccountSuspended
	}

	rawToken, tokenHash, err := GenerateSessionToken()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	expiresAt := now.Add(s.sessionTTL)

	sess := &models.AdminSession{
		AdminID:    admin.ID,
		TokenHash:  tokenHash,
		DeviceID:   meta.DeviceID,
		DeviceName: meta.DeviceName,
		IPAddress:  meta.IPAddress,
		UserAgent:  meta.UserAgent,
		LastLogin:  now,
		LastSeenAt: now,
		ExpiresAt:  expiresAt,
	}
	if err := s.sessions.Create(ctx, sess); err != nil {
		return nil, err
	}
	_ = s.admins.UpdateLastLogin(ctx, admin.ID, now)

	principal := &AdminPrincipal{
		AdminID:            admin.ID,
		SessionID:          sess.ID,
		Email:              admin.Email,
		Name:               admin.Name,
		Role:               admin.Role,
		MustChangePassword: admin.MustChangePassword,
		ExpiresAt:          expiresAt,
	}
	shared.WriteCachedJSON(ctx, s.cache, s.keys.Build("sess", "admin", tokenHash), principal, adminSessionCacheTTL)

	return &AdminAuthResult{
		Admin:     admin,
		RawToken:  rawToken,
		ExpiresAt: expiresAt,
	}, nil
}

// Authenticate validates a raw admin session token via cache then Postgres.
func (s *AdminAuthService) Authenticate(ctx context.Context, rawToken string) (*AdminPrincipal, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, shared.ErrUnauthenticated
	}

	tokenHash := HashToken(rawToken)
	cacheKey := s.keys.Build("sess", "admin", tokenHash)
	now := time.Now().UTC()

	if p, ok := shared.ReadCachedJSON[AdminPrincipal](ctx, s.cache, cacheKey); ok && p.ExpiresAt.After(now) {
		return p, nil
	}

	sess, err := s.sessions.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, shared.ErrUnauthenticated
	}
	if sess.Revoked || sess.RevokedAt != nil || !sess.ExpiresAt.After(now) {
		return nil, shared.ErrUnauthenticated
	}

	admin, err := s.admins.FindByID(ctx, sess.AdminID)
	if err != nil || admin.Status != models.AdminStatusActive {
		return nil, shared.ErrUnauthenticated
	}

	principal := &AdminPrincipal{
		AdminID:            admin.ID,
		SessionID:          sess.ID,
		Email:              admin.Email,
		Name:               admin.Name,
		Role:               admin.Role,
		MustChangePassword: admin.MustChangePassword,
		ExpiresAt:          sess.ExpiresAt,
	}
	cacheTTL := time.Until(sess.ExpiresAt)
	if cacheTTL > adminSessionCacheTTL {
		cacheTTL = adminSessionCacheTTL
	}
	shared.WriteCachedJSON(ctx, s.cache, cacheKey, principal, cacheTTL)
	_ = s.sessions.Touch(ctx, sess.ID, now)

	return principal, nil
}

// ChangePassword verifies the current password, sets a new one, clears must_change_password,
// and refreshes the active cached session principal.
func (s *AdminAuthService) ChangePassword(ctx context.Context, rawToken string, principal *AdminPrincipal, in AdminChangePasswordInput) error {
	if principal == nil {
		return shared.ErrUnauthenticated
	}
	if in.CurrentPassword == in.NewPassword {
		return shared.ErrInvalidInput
	}

	admin, err := s.admins.FindByID(ctx, principal.AdminID)
	if err != nil {
		return shared.ErrUnauthenticated
	}

	ok, err := VerifyPassword(in.CurrentPassword, admin.PasswordHash)
	if err != nil || !ok {
		return shared.ErrInvalidCredentials
	}

	newHash, err := HashPassword(in.NewPassword)
	if err != nil {
		return err
	}
	if err := s.admins.UpdatePassword(ctx, admin.ID, newHash); err != nil {
		return err
	}

	if s.cache != nil && strings.TrimSpace(rawToken) != "" {
		updated := *principal
		updated.MustChangePassword = false
		cacheTTL := time.Until(updated.ExpiresAt)
		if cacheTTL > adminSessionCacheTTL {
			cacheTTL = adminSessionCacheTTL
		}
		if cacheTTL > 0 {
			shared.WriteCachedJSON(ctx, s.cache, s.keys.Build("sess", "admin", HashToken(rawToken)), &updated, cacheTTL)
		}
	}
	return nil
}

// Logout revokes an admin session in Postgres and cache.
func (s *AdminAuthService) Logout(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}
	tokenHash := HashToken(rawToken)
	if err := s.sessions.RevokeByTokenHash(ctx, tokenHash, time.Now().UTC()); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, s.keys.Build("sess", "admin", tokenHash))
	}
	return nil
}
