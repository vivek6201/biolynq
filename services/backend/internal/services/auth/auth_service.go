package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

const defaultSessionTTL = 7 * 24 * time.Hour

// ClientMeta captures device/network context for session auditing.
type ClientMeta struct {
	DeviceID   string
	DeviceName string
	IPAddress  string
	UserAgent  string
}

// RegisterInput holds user registration fields.
type RegisterInput struct {
	Email       string `json:"email" validate:"required,email,max=255"`
	Password    string `json:"password" validate:"required,min=8,max=128"`
	Username    string `json:"username" validate:"required,username"`
	DisplayName string `json:"display_name" validate:"omitempty,max=120"`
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

// UserPrincipal represents an authenticated creator/user on a request.
type UserPrincipal struct {
	UserID    uuid.UUID `json:"user_id"`
	SessionID uuid.UUID `json:"session_id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	ExpiresAt time.Time `json:"expires_at"`
}

// AuthService orchestrates user registration, login, and stateful session management.
type AuthService struct {
	users      authrepo.UserRepository
	sessions   authrepo.SessionRepository
	profiles   profilerepo.Repository
	cache      cache.Store
	keys       cache.Keys
	sessionTTL time.Duration
}

// NewAuthService constructs an AuthService.
func NewAuthService(
	users authrepo.UserRepository,
	sessions authrepo.SessionRepository,
	profiles profilerepo.Repository,
	store cache.Store,
) *AuthService {
	return &AuthService{
		users:      users,
		sessions:   sessions,
		profiles:   profiles,
		cache:      store,
		sessionTTL: defaultSessionTTL,
	}
}

// Register creates a new User + default Profile transactionally and opens a session.
func (s *AuthService) Register(ctx context.Context, in RegisterInput, meta ClientMeta) (*AuthResult, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Username = strings.ToLower(strings.TrimSpace(in.Username))
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if in.DisplayName == "" {
		in.DisplayName = in.Username
	}

	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	if s.profiles != nil {
		exists, err := s.profiles.ExistsByUsername(ctx, in.Username)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, shared.ErrUsernameNotAvailable
		}
	}

	pwHash, err := HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Email:        in.Email,
		PasswordHash: pwHash,
		Status:       models.UserStatusActive,
	}
	profile := &models.Profile{
		Username:    in.Username,
		DisplayName: in.DisplayName,
		IsPublished: true,
	}

	if err := s.users.CreateWithProfile(ctx, user, profile); err != nil {
		if errors.Is(err, dberr.ErrConflict) {
			return nil, shared.ErrEmailOrUsernameTaken
		}
		return nil, err
	}

	rawToken, expiresAt, err := s.issueSession(ctx, user, meta)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:      user,
		RawToken:  rawToken,
		ExpiresAt: expiresAt,
	}, nil
}

// Login verifies credentials and issues a new stateful session.
func (s *AuthService) Login(ctx context.Context, in LoginInput, meta ClientMeta) (*AuthResult, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, shared.ErrInvalidCredentials
	}

	user, err := s.users.FindByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrInvalidCredentials
		}
		return nil, err
	}

	ok, err := VerifyPassword(in.Password, user.PasswordHash)
	if err != nil || !ok {
		return nil, shared.ErrInvalidCredentials
	}
	if user.Status != models.UserStatusActive {
		return nil, shared.ErrAccountSuspended
	}

	rawToken, expiresAt, err := s.issueSession(ctx, user, meta)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:      user,
		RawToken:  rawToken,
		ExpiresAt: expiresAt,
	}, nil
}

// Authenticate validates a raw session token against cache first, falling back to Postgres.
func (s *AuthService) Authenticate(ctx context.Context, rawToken string) (*UserPrincipal, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, shared.ErrUnauthenticated
	}

	tokenHash := HashToken(rawToken)
	cacheKey := s.keys.Build("sess", "user", tokenHash)
	now := time.Now().UTC()

	if p, ok := shared.ReadCachedJSON[UserPrincipal](ctx, s.cache, cacheKey); ok && p.ExpiresAt.After(now) {
		return p, nil
	}

	sess, err := s.sessions.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, shared.ErrUnauthenticated
	}
	if sess.RevokedAt != nil || !sess.ExpiresAt.After(now) {
		return nil, shared.ErrUnauthenticated
	}

	user, err := s.users.FindByID(ctx, sess.UserID)
	if err != nil || user.Status != models.UserStatusActive {
		return nil, shared.ErrUnauthenticated
	}

	username := ""
	if user.Profile != nil {
		username = user.Profile.Username
	}

	principal := &UserPrincipal{
		UserID:    user.ID,
		SessionID: sess.ID,
		Email:     user.Email,
		Username:  username,
		ExpiresAt: sess.ExpiresAt,
	}

	shared.WriteCachedJSON(ctx, s.cache, cacheKey, principal, time.Until(sess.ExpiresAt))
	_ = s.sessions.Touch(ctx, sess.ID, now)

	return principal, nil
}

// Logout revokes a single session in Postgres and removes it from cache.
func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}
	tokenHash := HashToken(rawToken)
	if err := s.sessions.RevokeByTokenHash(ctx, tokenHash, time.Now().UTC()); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, s.keys.Build("sess", "user", tokenHash))
	}
	return nil
}

// LogoutAll revokes every active session for a user in Postgres and cache.
func (s *AuthService) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	hashes, err := s.sessions.RevokeAllByUser(ctx, userID, time.Now().UTC())
	if err != nil {
		return err
	}
	s.evictSessions(ctx, hashes)
	return nil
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

// ListSessions returns all active (non-revoked, non-expired) sessions for userID.
func (s *AuthService) ListSessions(ctx context.Context, userID, currentSessionID uuid.UUID) ([]SessionInfo, error) {
	rows, err := s.sessions.ListActiveByUser(ctx, userID, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	out := make([]SessionInfo, 0, len(rows))
	for _, r := range rows {
		out = append(out, SessionInfo{
			ID:         r.ID,
			DeviceID:   r.DeviceID,
			DeviceName: r.DeviceName,
			IPAddress:  r.IPAddress,
			UserAgent:  r.UserAgent,
			LastLogin:  r.LastLogin,
			LastSeenAt: r.LastSeenAt,
			ExpiresAt:  r.ExpiresAt,
			IsCurrent:  r.ID == currentSessionID,
		})
	}
	return out, nil
}

// RevokeSession revokes a single session owned by userID and evicts it from cache.
func (s *AuthService) RevokeSession(ctx context.Context, userID, sessionID uuid.UUID) error {
	hash, err := s.sessions.RevokeByIDAndUser(ctx, sessionID, userID, time.Now().UTC())
	if err != nil {
		return err
	}
	s.evictSessions(ctx, []string{hash})
	return nil
}

// ChangePasswordInput holds current and new passwords for an authenticated user.
type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=128"`
}

// ChangePassword verifies the current password, updates the password hash,
// and revokes all other active sessions (keeping currentSessionID signed in).
func (s *AuthService) ChangePassword(ctx context.Context, userID, currentSessionID uuid.UUID, in ChangePasswordInput) (int, error) {
	if errs := utils.ValidateStruct(&in); errs != nil {
		return 0, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	if in.CurrentPassword == in.NewPassword {
		return 0, fmt.Errorf("%w: new password must be different from current password", shared.ErrInvalidInput)
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return 0, shared.ErrUnauthenticated
		}
		return 0, err
	}

	ok, err := VerifyPassword(in.CurrentPassword, user.PasswordHash)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, shared.ErrInvalidCredentials
	}

	newHash, err := HashPassword(in.NewPassword)
	if err != nil {
		return 0, err
	}
	if err := s.users.UpdatePasswordHash(ctx, user.ID, newHash); err != nil {
		return 0, err
	}

	hashes, err := s.sessions.RevokeAllExceptByUser(ctx, user.ID, currentSessionID, time.Now().UTC())
	if err != nil {
		return 0, err
	}
	s.evictSessions(ctx, hashes)
	return len(hashes), nil
}

func (s *AuthService) evictSessions(ctx context.Context, hashes []string) {
	if s.cache == nil || len(hashes) == 0 {
		return
	}
	keys := make([]string, 0, len(hashes))
	for _, h := range hashes {
		if h != "" {
			keys = append(keys, s.keys.Build("sess", "user", h))
		}
	}
	if len(keys) > 0 {
		_ = s.cache.Delete(ctx, keys...)
	}
}

func (s *AuthService) issueSession(ctx context.Context, user *models.User, meta ClientMeta) (string, time.Time, error) {
	rawToken, tokenHash, err := GenerateSessionToken()
	if err != nil {
		return "", time.Time{}, err
	}

	now := time.Now().UTC()
	expiresAt := now.Add(s.sessionTTL)

	sess := &models.Session{
		UserID:     user.ID,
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
		return "", time.Time{}, err
	}

	username := ""
	if user.Profile != nil {
		username = user.Profile.Username
	}

	principal := &UserPrincipal{
		UserID:    user.ID,
		SessionID: sess.ID,
		Email:     user.Email,
		Username:  username,
		ExpiresAt: expiresAt,
	}
	shared.WriteCachedJSON(ctx, s.cache, s.keys.Build("sess", "user", tokenHash), principal, s.sessionTTL)

	return rawToken, expiresAt, nil
}
