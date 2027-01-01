package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	stdhtml "html"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/email"
	"github.com/vivek6201/biolynq/internal/models"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// AuthService orchestrates user registration, login, and stateful session management.
type AuthService struct {
	users         authrepo.UserRepository
	sessions      authrepo.SessionRepository
	oauthAccounts authrepo.OAuthAccountRepository
	profiles      profilerepo.Repository
	cache         cache.Store
	keys          cache.Keys
	sessionTTL    time.Duration
	emailSender   email.Sender
	appURL        string
	planResolver  PlanResolver
}

// WithPlanResolver attaches a dynamic DB-driven entitlement resolver to AuthService.
func (s *AuthService) WithPlanResolver(resolver PlanResolver) *AuthService {
	s.planResolver = resolver
	return s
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

// WithEmailSender configures the swappable email sender and frontend base URL
// used for verification links, OTP codes, welcome emails, and security alerts.
func (s *AuthService) WithEmailSender(sender email.Sender, appURL string) *AuthService {
	s.emailSender = sender
	s.appURL = strings.TrimRight(strings.TrimSpace(appURL), "/")
	return s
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
	if !in.AcceptedTerms {
		return nil, fmt.Errorf("%w: you must agree to the Terms of Service and Privacy Policy", shared.ErrInvalidInput)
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

	acceptedAt := time.Now().UTC()
	user := &models.User{
		Email:           in.Email,
		PasswordHash:    pwHash,
		Status:          models.UserStatusActive,
		TermsAcceptedAt: &acceptedAt,
		TermsVersion:    CurrentTermsVersion,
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

	if err := s.SendVerificationEmail(ctx, user.ID); err != nil {
		slog.Warn("failed to send initial verification email", "user_id", user.ID, "error", err)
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
		return nil, accountSuspendedError(user)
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
		planExpired := p.PlanExpiresAt != nil && !p.PlanExpiresAt.After(now)
		if (s.planResolver == nil || p.Entitlements != nil) && !planExpired {
			return p, nil
		}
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

	plan := user.EffectivePlan()
	var entitlements any
	if s.planResolver != nil {
		if resolved, err := s.planResolver(ctx, plan); err == nil {
			entitlements = resolved
		}
	}
	var planExpiresAt *time.Time
	if plan != models.UserPlanFree {
		planExpiresAt = user.PlanExpiresAt
	}
	principal := &UserPrincipal{
		UserID:        user.ID,
		SessionID:     sess.ID,
		Email:         user.Email,
		Username:      username,
		EmailVerified: user.EmailVerifiedAt != nil,
		Plan:          plan,
		PlanExpiresAt: planExpiresAt,
		Entitlements:  entitlements,
		ExpiresAt:     sess.ExpiresAt,
	}

	if s.planResolver == nil || entitlements != nil {
		shared.WriteCachedJSON(ctx, s.cache, cacheKey, principal, time.Until(sess.ExpiresAt))
	}
	_ = s.sessions.Touch(ctx, sess.ID, now)

	return principal, nil
}

// DeleteAccount verifies the user typed "DELETE", records an AccountDeletionEvent,
// soft-deletes the user/profile/links, revokes all sessions, and purges related caches.
func (s *AuthService) DeleteAccount(ctx context.Context, userID uuid.UUID, in DeleteAccountInput, meta ClientMeta) error {
	in.Reason = strings.TrimSpace(in.Reason)
	if errs := utils.ValidateStruct(&in); errs != nil {
		return fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	if strings.TrimSpace(in.Confirmation) != "DELETE" {
		return fmt.Errorf("%w: please type DELETE to confirm account deletion", shared.ErrInvalidInput)
	}

	// Lookup user before soft delete so we can send a confirmation email afterward.
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrNotFound
		}
		return err
	}

	now := time.Now().UTC()
	event := &models.AccountDeletionEvent{
		UserID:             userID,
		ConfirmationMethod: "typed_delete",
		Reason:             in.Reason,
		IPAddress:          meta.IPAddress,
		UserAgent:          meta.UserAgent,
		ConfirmedAt:        now,
	}

	res, err := s.users.SoftDeleteAccount(ctx, userID, event)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrNotFound
		}
		return err
	}

	if s.cache != nil && res != nil {
		for _, hash := range res.RevokedTokenHashes {
			_ = s.cache.Delete(ctx, s.keys.Build("sess", "user", hash))
		}
		if res.Username != "" {
			_ = s.cache.Delete(ctx, s.keys.Build("profile", "public", strings.ToLower(res.Username)))
		}
		for _, code := range res.ShortCodes {
			_ = s.cache.Delete(ctx, s.keys.Build("redirect", "short", strings.ToLower(code)))
		}
	}

	if s.emailSender != nil && user.Email != "" {
		name := user.Email
		if user.Profile != nil && strings.TrimSpace(user.Profile.DisplayName) != "" {
			name = user.Profile.DisplayName
		}
		subject := "Your BioLynq account has been deleted"
		text := fmt.Sprintf(
			"Hi %s,\n\nThis confirms that your BioLynq account has been deleted at %s UTC.\nYour public bio page, bio links, and short links have been deactivated, and all active sessions were signed out.\n\nReason recorded: %s\n\nIf you did not request this, please contact support@biolynq.in immediately.",
			name,
			now.Format("2006-01-02 15:04:05"),
			in.Reason,
		)
		html := fmt.Sprintf(
			"<p>Hi %s,</p><p>This confirms that your <strong>BioLynq</strong> account has been deleted at %s UTC.</p><p>Your public bio page, bio links, and short links have been deactivated, and all active sessions have been signed out.</p><p><strong>Reason recorded:</strong> %s</p><p>If you did not request this, please contact <a href=\"mailto:support@biolynq.in\">support@biolynq.in</a> immediately.</p>",
			stdhtml.EscapeString(name),
			now.Format("2006-01-02 15:04:05"),
			stdhtml.EscapeString(in.Reason),
		)
		if err := s.emailSender.Send(ctx, email.Message{
			From:    email.FromNoReply,
			To:      user.Email,
			Subject: subject,
			HTML:    html,
			Text:    text,
		}); err != nil {
			slog.Warn("failed to enqueue account deleted email", "user_id", userID, "error", err)
		}
	}

	slog.Info("account soft-deleted", "user_id", userID, "ip", meta.IPAddress, "confirmed_at", now)
	return nil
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

	if s.emailSender != nil {
		displayName := ""
		if user.Profile != nil {
			displayName = user.Profile.DisplayName
		}
		settingsURL := s.buildAppURL("/dashboard/settings")
		if err := s.emailSender.SendPasswordChanged(ctx, user.Email, displayName, settingsURL); err != nil {
			slog.Warn("failed to send password changed email", "user_id", user.ID, "error", err)
		}
	}
	return len(hashes), nil
}

func (s *AuthService) buildAppURL(path string) string {
	base := s.appURL
	if base == "" {
		base = "http://localhost:3000"
	}
	return base + path
}

func generateSixDigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
