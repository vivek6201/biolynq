package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
)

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
