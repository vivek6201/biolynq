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
	if s.cache != nil && len(hashes) > 0 {
		keys := make([]string, 0, len(hashes))
		for _, h := range hashes {
			keys = append(keys, s.keys.Build("sess", "user", h))
		}
		_ = s.cache.Delete(ctx, keys...)
	}
	return nil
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
