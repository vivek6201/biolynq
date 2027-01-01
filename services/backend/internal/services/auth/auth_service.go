package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	stdhtml "html"
	"log/slog"
	"math/big"
	"net/url"
	"regexp"
	"strconv"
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

var nonUsernameChars = regexp.MustCompile(`[^a-z0-9_-]+`)

// ClientMeta captures device/network context for session auditing.
type ClientMeta struct {
	DeviceID   string
	DeviceName string
	IPAddress  string
	UserAgent  string
}

// CurrentTermsVersion is stamped on users.terms_version when they accept Terms & Privacy.
const CurrentTermsVersion = "2026-12-31"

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

// DeleteAccountInput holds the user's explicit confirmation to soft-delete their account.
type DeleteAccountInput struct {
	Confirmation string `json:"confirmation" validate:"required"`
	Reason       string `json:"reason" validate:"required,min=3,max=500"`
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

// SendVerificationEmail generates a 6-digit hashed verification code, stores it in Redis,
// enforces a 60s resend cooldown, and dispatches the verification email via the configured adapter.
func (s *AuthService) SendVerificationEmail(ctx context.Context, userID uuid.UUID) error {
	if s.emailSender == nil || s.cache == nil {
		return nil
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrUnauthenticated
		}
		return err
	}
	if user.EmailVerifiedAt != nil {
		return fmt.Errorf("%w: email is already verified", shared.ErrInvalidInput)
	}

	cooldownKey := s.keys.Build("verify", "email", "cooldown", userID.String())
	if raw, err := s.cache.Get(ctx, cooldownKey); err == nil && len(raw) > 0 {
		return fmt.Errorf("%w: please wait a moment before requesting another code", shared.ErrInvalidInput)
	}

	code, err := generateSixDigitCode()
	if err != nil {
		return err
	}

	codeKey := s.keys.Build("verify", "email", "code", userID.String())
	attemptsKey := s.keys.Build("verify", "email", "attempts", userID.String())

	if err := s.cache.Set(ctx, codeKey, []byte(HashToken(code)), emailVerifyTTL); err != nil {
		return err
	}
	_ = s.cache.Delete(ctx, attemptsKey)
	_ = s.cache.Set(ctx, cooldownKey, []byte("1"), emailVerifyCooldown)

	verifyURL := s.buildAppURL("/verify-email?code=" + url.QueryEscape(code))
	return s.emailSender.SendEmailVerification(ctx, user.Email, verifyURL, code, emailVerifyTTLMinutes)
}

// VerifyEmail validates the 6-digit code, marks the user's email as verified in Postgres,
// invalidates the active session cache entry, and sends a welcome email.
func (s *AuthService) VerifyEmail(ctx context.Context, userID uuid.UUID, rawToken, code string) error {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return fmt.Errorf("%w: enter the 6-digit verification code", shared.ErrInvalidInput)
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrUnauthenticated
		}
		return err
	}
	if user.EmailVerifiedAt != nil {
		return nil
	}
	if s.cache == nil {
		return fmt.Errorf("%w: verification store unavailable", shared.ErrInvalidInput)
	}

	codeKey := s.keys.Build("verify", "email", "code", userID.String())
	attemptsKey := s.keys.Build("verify", "email", "attempts", userID.String())

	storedHash, err := s.cache.Get(ctx, codeKey)
	if err != nil {
		if errors.Is(err, cache.ErrCacheNotFound) {
			return fmt.Errorf("%w: verification code expired or not found", shared.ErrInvalidInput)
		}
		return err
	}
	if len(storedHash) == 0 {
		return fmt.Errorf("%w: verification code expired or not found", shared.ErrInvalidInput)
	}

	attempts := 0
	if rawAttempts, err := s.cache.Get(ctx, attemptsKey); err == nil {
		attempts, _ = strconv.Atoi(string(rawAttempts))
	}
	if attempts >= emailVerifyMaxAttempts {
		_ = s.cache.Delete(ctx, codeKey, attemptsKey)
		return fmt.Errorf("%w: too many invalid attempts, request a new code", shared.ErrInvalidInput)
	}

	candidateHash := HashToken(code)
	if subtle.ConstantTimeCompare(storedHash, []byte(candidateHash)) != 1 {
		_ = s.cache.Set(ctx, attemptsKey, []byte(strconv.Itoa(attempts+1)), emailVerifyTTL)
		return fmt.Errorf("%w: invalid verification code", shared.ErrInvalidInput)
	}

	now := time.Now().UTC()
	if err := s.users.MarkEmailVerified(ctx, user.ID, now); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, codeKey, attemptsKey, s.keys.Build("verify", "email", "cooldown", userID.String()))
	if strings.TrimSpace(rawToken) != "" {
		_ = s.cache.Delete(ctx, s.keys.Build("sess", "user", HashToken(rawToken)))
	}

	if s.emailSender != nil {
		displayName := ""
		if user.Profile != nil {
			displayName = user.Profile.DisplayName
		}
		if err := s.emailSender.SendWelcome(ctx, user.Email, displayName, s.buildAppURL("/dashboard")); err != nil {
			slog.Warn("failed to send welcome email", "user_id", user.ID, "error", err)
		}
	}
	return nil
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

// RequestEmailOTP generates a single-use 6-digit login OTP, stores its SHA-256 hash in Redis,
// and asynchronously dispatches it via email.Sender. It returns nil on cooldown to avoid leaking
// account existence or hitting email provider rate limits.
func (s *AuthService) RequestEmailOTP(ctx context.Context, rawEmail string) error {
	emailAddr := strings.ToLower(strings.TrimSpace(rawEmail))
	if emailAddr == "" || !strings.Contains(emailAddr, "@") {
		return fmt.Errorf("%w: enter a valid email address", shared.ErrInvalidInput)
	}
	if s.emailSender == nil || s.cache == nil {
		return nil
	}

	cooldownKey := s.keys.Build("otp", "login", "cooldown", emailAddr)
	if raw, err := s.cache.Get(ctx, cooldownKey); err == nil && len(raw) > 0 {
		return nil
	}

	code, err := generateSixDigitCode()
	if err != nil {
		return err
	}

	codeKey := s.keys.Build("otp", "login", "code", emailAddr)
	attemptsKey := s.keys.Build("otp", "login", "attempts", emailAddr)

	if err := s.cache.Set(ctx, codeKey, []byte(HashToken(code)), loginOTPTTL); err != nil {
		return err
	}
	_ = s.cache.Delete(ctx, attemptsKey)
	_ = s.cache.Set(ctx, cooldownKey, []byte("1"), loginOTPCooldown)

	return s.emailSender.SendOTP(ctx, emailAddr, code, loginOTPTTLMinutes)
}

// VerifyEmailOTP verifies a single-use 6-digit login OTP, signs in an existing user
// (marking their email verified) or auto-provisions a new account, and opens a session.
func (s *AuthService) VerifyEmailOTP(ctx context.Context, rawEmail, code string, meta ClientMeta) (*AuthResult, error) {
	emailAddr := strings.ToLower(strings.TrimSpace(rawEmail))
	code = strings.TrimSpace(code)
	if emailAddr == "" || !strings.Contains(emailAddr, "@") {
		return nil, fmt.Errorf("%w: enter a valid email address", shared.ErrInvalidInput)
	}
	if len(code) != 6 {
		return nil, fmt.Errorf("%w: enter the 6-digit code", shared.ErrInvalidInput)
	}
	if s.cache == nil {
		return nil, fmt.Errorf("%w: verification store unavailable", shared.ErrInvalidInput)
	}

	codeKey := s.keys.Build("otp", "login", "code", emailAddr)
	attemptsKey := s.keys.Build("otp", "login", "attempts", emailAddr)

	storedHash, err := s.cache.Get(ctx, codeKey)
	if err != nil {
		if errors.Is(err, cache.ErrCacheNotFound) {
			return nil, fmt.Errorf("%w: code expired or not found", shared.ErrInvalidInput)
		}
		return nil, err
	}
	if len(storedHash) == 0 {
		return nil, fmt.Errorf("%w: code expired or not found", shared.ErrInvalidInput)
	}

	attempts := 0
	if rawAttempts, err := s.cache.Get(ctx, attemptsKey); err == nil {
		attempts, _ = strconv.Atoi(string(rawAttempts))
	}
	if attempts >= loginOTPMaxAttempts {
		_ = s.cache.Delete(ctx, codeKey, attemptsKey)
		return nil, fmt.Errorf("%w: too many invalid attempts, request a new code", shared.ErrInvalidInput)
	}

	candidateHash := HashToken(code)
	if subtle.ConstantTimeCompare(storedHash, []byte(candidateHash)) != 1 {
		_ = s.cache.Set(ctx, attemptsKey, []byte(strconv.Itoa(attempts+1)), loginOTPTTL)
		return nil, fmt.Errorf("%w: invalid sign-in code", shared.ErrInvalidInput)
	}

	_ = s.cache.Delete(ctx, codeKey, attemptsKey, s.keys.Build("otp", "login", "cooldown", emailAddr))

	now := time.Now().UTC()
	user, err := s.users.FindByEmail(ctx, emailAddr)
	if err != nil {
		if !errors.Is(err, dberr.ErrNotFound) {
			return nil, err
		}
		user, err = s.provisionPasswordlessUser(ctx, emailAddr, now)
		if err != nil {
			return nil, err
		}
	} else {
		if user.Status != models.UserStatusActive {
			return nil, accountSuspendedError(user)
		}
		if user.EmailVerifiedAt == nil {
			if err := s.users.MarkEmailVerified(ctx, user.ID, now); err == nil {
				user.EmailVerifiedAt = &now
			}
		}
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

func (s *AuthService) provisionPasswordlessUser(ctx context.Context, emailAddr string, now time.Time) (*models.User, error) {
	randSecret := make([]byte, 32)
	if _, err := rand.Read(randSecret); err != nil {
		return nil, err
	}
	pwHash, err := HashPassword(hex.EncodeToString(randSecret))
	if err != nil {
		return nil, err
	}

	base := strings.Split(emailAddr, "@")[0]
	base = strings.ToLower(nonUsernameChars.ReplaceAllString(base, ""))
	if len(base) < 3 {
		base = "creator"
	}
	if len(base) > 24 {
		base = base[:24]
	}
	username := base
	if s.profiles != nil {
		if exists, err := s.profiles.ExistsByUsername(ctx, username); err == nil && exists {
			suffix, err := rand.Int(rand.Reader, big.NewInt(9000))
			if err == nil {
				username = fmt.Sprintf("%s-%d", base, 1000+suffix.Int64())
			}
		}
	}

	user := &models.User{
		Email:           emailAddr,
		PasswordHash:    pwHash,
		Status:          models.UserStatusActive,
		EmailVerifiedAt: &now,
		TermsAcceptedAt: &now,
		TermsVersion:    CurrentTermsVersion,
	}
	profile := &models.Profile{
		Username:    username,
		DisplayName: base,
		IsPublished: true,
	}
	if err := s.users.CreateWithProfile(ctx, user, profile); err != nil {
		return nil, err
	}

	if s.emailSender != nil {
		if err := s.emailSender.SendWelcome(ctx, user.Email, profile.DisplayName, s.buildAppURL("/dashboard")); err != nil {
			slog.Warn("failed to send welcome email for otp signup", "user_id", user.ID, "error", err)
		}
	}
	return user, nil
}

// RequestPasswordReset generates a single-use 6-digit password reset code, stores its hash in Redis,
// and dispatches the reset email asynchronously. Always returns nil on unknown email or cooldown
// to prevent account enumeration.
func (s *AuthService) RequestPasswordReset(ctx context.Context, rawEmail string) error {
	emailAddr := strings.ToLower(strings.TrimSpace(rawEmail))
	if emailAddr == "" || !strings.Contains(emailAddr, "@") {
		return fmt.Errorf("%w: enter a valid email address", shared.ErrInvalidInput)
	}
	if s.emailSender == nil || s.cache == nil {
		return nil
	}

	cooldownKey := s.keys.Build("reset", "password", "cooldown", emailAddr)
	if raw, err := s.cache.Get(ctx, cooldownKey); err == nil && len(raw) > 0 {
		return nil
	}

	user, err := s.users.FindByEmail(ctx, emailAddr)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			// Still set cooldown so attackers cannot probe timing or spam lookups.
			_ = s.cache.Set(ctx, cooldownKey, []byte("1"), resetPasswordCooldown)
			return nil
		}
		return err
	}
	if user.Status != models.UserStatusActive {
		return nil
	}

	code, err := generateSixDigitCode()
	if err != nil {
		return err
	}

	codeKey := s.keys.Build("reset", "password", "code", emailAddr)
	attemptsKey := s.keys.Build("reset", "password", "attempts", emailAddr)

	if err := s.cache.Set(ctx, codeKey, []byte(HashToken(code)), resetPasswordTTL); err != nil {
		return err
	}
	_ = s.cache.Delete(ctx, attemptsKey)
	_ = s.cache.Set(ctx, cooldownKey, []byte("1"), resetPasswordCooldown)

	resetURL := s.buildAppURL("/reset-password?email=" + url.QueryEscape(emailAddr) + "&code=" + url.QueryEscape(code))
	return s.emailSender.SendPasswordReset(ctx, emailAddr, resetURL, code, resetPasswordTTLMin)
}

// ResetPassword verifies the reset code, updates the password hash, revokes ALL active sessions,
// and dispatches a password-changed security alert email.
func (s *AuthService) ResetPassword(ctx context.Context, rawEmail, code, newPassword string) error {
	emailAddr := strings.ToLower(strings.TrimSpace(rawEmail))
	code = strings.TrimSpace(code)
	if emailAddr == "" || !strings.Contains(emailAddr, "@") {
		return fmt.Errorf("%w: enter a valid email address", shared.ErrInvalidInput)
	}
	if len(code) != 6 {
		return fmt.Errorf("%w: enter the 6-digit reset code", shared.ErrInvalidInput)
	}
	if len(newPassword) < 8 || len(newPassword) > 128 {
		return fmt.Errorf("%w: password must be between 8 and 128 characters", shared.ErrInvalidInput)
	}
	if s.cache == nil {
		return fmt.Errorf("%w: reset store unavailable", shared.ErrInvalidInput)
	}

	codeKey := s.keys.Build("reset", "password", "code", emailAddr)
	attemptsKey := s.keys.Build("reset", "password", "attempts", emailAddr)

	storedHash, err := s.cache.Get(ctx, codeKey)
	if err != nil {
		if errors.Is(err, cache.ErrCacheNotFound) {
			return fmt.Errorf("%w: reset code expired or not found", shared.ErrInvalidInput)
		}
		return err
	}
	if len(storedHash) == 0 {
		return fmt.Errorf("%w: reset code expired or not found", shared.ErrInvalidInput)
	}

	attempts := 0
	if rawAttempts, err := s.cache.Get(ctx, attemptsKey); err == nil {
		attempts, _ = strconv.Atoi(string(rawAttempts))
	}
	if attempts >= resetPasswordMaxTries {
		_ = s.cache.Delete(ctx, codeKey, attemptsKey)
		return fmt.Errorf("%w: too many invalid attempts, request a new code", shared.ErrInvalidInput)
	}

	if subtle.ConstantTimeCompare(storedHash, []byte(HashToken(code))) != 1 {
		_ = s.cache.Set(ctx, attemptsKey, []byte(strconv.Itoa(attempts+1)), resetPasswordTTL)
		return fmt.Errorf("%w: invalid reset code", shared.ErrInvalidInput)
	}

	user, err := s.users.FindByEmail(ctx, emailAddr)
	if err != nil {
		return fmt.Errorf("%w: reset code expired or not found", shared.ErrInvalidInput)
	}

	newHash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePasswordHash(ctx, user.ID, newHash); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, codeKey, attemptsKey, s.keys.Build("reset", "password", "cooldown", emailAddr))

	if hashes, err := s.sessions.RevokeAllByUser(ctx, user.ID, time.Now().UTC()); err == nil {
		s.evictSessions(ctx, hashes)
	}

	if s.emailSender != nil {
		displayName := ""
		if user.Profile != nil {
			displayName = user.Profile.DisplayName
		}
		if err := s.emailSender.SendPasswordChanged(ctx, user.Email, displayName, s.buildAppURL("/dashboard/settings")); err != nil {
			slog.Warn("failed to send password changed alert after reset", "user_id", user.ID, "error", err)
		}
	}
	return nil
}
func accountSuspendedError(user *models.User) error {
	if user != nil {
		if reason := strings.TrimSpace(user.StatusReason); reason != "" {
			return fmt.Errorf("%w: %s", shared.ErrAccountSuspended, reason)
		}
	}
	return shared.ErrAccountSuspended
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

func (s *AuthService) enforceSessionLimit(ctx context.Context, userID uuid.UUID, now time.Time) {
	if s.sessions == nil || maxConcurrentSessions <= 0 {
		return
	}
	active, err := s.sessions.ListActiveByUser(ctx, userID, now)
	if err != nil || len(active) < maxConcurrentSessions {
		return
	}
	// ListActiveByUser is ordered by last_seen_at DESC; revoke oldest overflow entries.
	var evicted []string
	for _, old := range active[maxConcurrentSessions-1:] {
		if hash, err := s.sessions.RevokeByIDAndUser(ctx, old.ID, userID, now); err == nil && hash != "" {
			evicted = append(evicted, hash)
		} else if err != nil {
			slog.Warn("failed to revoke overflow session", "user_id", userID, "session_id", old.ID, "error", err)
		}
	}
	s.evictSessions(ctx, evicted)
}

func (s *AuthService) issueSession(ctx context.Context, user *models.User, meta ClientMeta) (string, time.Time, error) {
	rawToken, tokenHash, err := GenerateSessionToken()
	if err != nil {
		return "", time.Time{}, err
	}

	now := time.Now().UTC()
	s.enforceSessionLimit(ctx, user.ID, now)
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
		ExpiresAt:     expiresAt,
	}
	if s.planResolver == nil || entitlements != nil {
		shared.WriteCachedJSON(ctx, s.cache, s.keys.Build("sess", "user", tokenHash), principal, s.sessionTTL)
	}

	return rawToken, expiresAt, nil
}
