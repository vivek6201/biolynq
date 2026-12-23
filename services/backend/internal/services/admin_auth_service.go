package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	redisadapter "github.com/vivek6201/biolynq/internal/adapters/redis"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository"
	"github.com/vivek6201/biolynq/internal/utils"
)

const defaultAdminSessionTTL = 12 * time.Hour

// AdminPrincipal represents an authenticated internal administrator.
type AdminPrincipal struct {
	AdminID   uuid.UUID        `json:"admin_id"`
	SessionID uuid.UUID        `json:"session_id"`
	Email     string           `json:"email"`
	Name      string           `json:"name"`
	Role      models.AdminRole `json:"role"`
	ExpiresAt time.Time        `json:"expires_at"`
}

// AdminAuthResult is returned on successful admin login.
type AdminAuthResult struct {
	Admin     *models.Admin
	RawToken  string
	ExpiresAt time.Time
}

// AdminAuthService orchestrates isolated authentication for internal admins.
type AdminAuthService struct {
	admins     repository.AdminRepository
	sessions   repository.AdminSessionRepository
	cache      redisadapter.Store
	keys       redisadapter.Keys
	sessionTTL time.Duration
}

// NewAdminAuthService constructs an AdminAuthService.
func NewAdminAuthService(
	admins repository.AdminRepository,
	sessions repository.AdminSessionRepository,
	cache redisadapter.Store,
) *AdminAuthService {
	return &AdminAuthService{
		admins:     admins,
		sessions:   sessions,
		cache:      cache,
		sessionTTL: defaultAdminSessionTTL,
	}
}

// Login verifies admin credentials and creates an isolated admin session.
func (s *AdminAuthService) Login(ctx context.Context, in LoginInput, meta ClientMeta) (*AdminAuthResult, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, ErrInvalidCredentials
	}

	admin, err := s.admins.FindByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	ok, err := VerifyPassword(in.Password, admin.PasswordHash)
	if err != nil || !ok {
		return nil, ErrInvalidCredentials
	}
	if admin.Status != models.AdminStatusActive {
		return nil, ErrAccountSuspended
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
		AdminID:   admin.ID,
		SessionID: sess.ID,
		Email:     admin.Email,
		Name:      admin.Name,
		Role:      admin.Role,
		ExpiresAt: expiresAt,
	}
	writeCachedJSON(ctx, s.cache, s.keys.Build("sess", "admin", tokenHash), principal, s.sessionTTL)

	return &AdminAuthResult{
		Admin:     admin,
		RawToken:  rawToken,
		ExpiresAt: expiresAt,
	}, nil
}

// Authenticate validates a raw admin session token via Redis then Postgres.
func (s *AdminAuthService) Authenticate(ctx context.Context, rawToken string) (*AdminPrincipal, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, ErrUnauthenticated
	}

	tokenHash := HashToken(rawToken)
	cacheKey := s.keys.Build("sess", "admin", tokenHash)
	now := time.Now().UTC()

	if p, ok := readCachedJSON[AdminPrincipal](ctx, s.cache, cacheKey); ok && p.ExpiresAt.After(now) {
		return p, nil
	}

	sess, err := s.sessions.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, ErrUnauthenticated
	}
	if sess.Revoked || sess.RevokedAt != nil || !sess.ExpiresAt.After(now) {
		return nil, ErrUnauthenticated
	}

	admin, err := s.admins.FindByID(ctx, sess.AdminID)
	if err != nil || admin.Status != models.AdminStatusActive {
		return nil, ErrUnauthenticated
	}

	principal := &AdminPrincipal{
		AdminID:   admin.ID,
		SessionID: sess.ID,
		Email:     admin.Email,
		Name:      admin.Name,
		Role:      admin.Role,
		ExpiresAt: sess.ExpiresAt,
	}
	writeCachedJSON(ctx, s.cache, cacheKey, principal, time.Until(sess.ExpiresAt))
	_ = s.sessions.Touch(ctx, sess.ID, now)

	return principal, nil
}

// Logout revokes an admin session in Postgres and Redis.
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
