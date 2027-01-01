package auth

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/shared"
)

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
