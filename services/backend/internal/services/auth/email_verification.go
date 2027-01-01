package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
)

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
