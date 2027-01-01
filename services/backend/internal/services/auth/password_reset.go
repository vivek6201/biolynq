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

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
)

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
