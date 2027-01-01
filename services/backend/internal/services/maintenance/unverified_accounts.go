package maintenance

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/email"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
)

const (
	// DefaultUnverifiedMaxAge is the grace window before unverified accounts are disabled.
	DefaultUnverifiedMaxAge = 12 * time.Hour
	// DefaultUnverifiedSweepInterval controls how often unverified accounts are checked.
	DefaultUnverifiedSweepInterval = 15 * time.Minute
)

// UnverifiedAccountRepository is the minimal persistence contract for disabling stale unverified accounts.
type UnverifiedAccountRepository interface {
	SuspendUnverifiedBefore(ctx context.Context, cutoff, now time.Time) (*authrepo.SuspendedUnverifiedResult, error)
}

// DisableUnverifiedAccountsTask returns a maintenance Task that disables active accounts
// whose email remains unverified past maxAge (12 hours), revokes cached sessions, and queues notice emails.
func DisableUnverifiedAccountsTask(
	users UnverifiedAccountRepository,
	cacheStore cache.Store,
	emailSender email.Sender,
) Task {
	var keys cache.Keys
	return Task{
		Name:     "disable_unverified_accounts",
		Interval: DefaultUnverifiedSweepInterval,
		Run: func(ctx context.Context, now time.Time) error {
			if users == nil {
				return nil
			}
			cutoff := now.Add(-DefaultUnverifiedMaxAge)
			res, err := users.SuspendUnverifiedBefore(ctx, cutoff, now)
			if err != nil {
				return err
			}
			if res == nil || len(res.Users) == 0 {
				return nil
			}

			if cacheStore != nil {
				for _, hash := range res.RevokedTokenHashes {
					if hash != "" {
						_ = cacheStore.Delete(ctx, keys.Build("sess", "user", hash))
					}
				}
			}

			if emailSender != nil {
				for _, u := range res.Users {
					if u.Email == "" {
						continue
					}
					if err := emailSender.Send(ctx, email.Message{
						To:      u.Email,
						Subject: "Your BioLynq account has been disabled",
						Text:    fmt.Sprintf("Your BioLynq account (%s) was disabled because your email address was not verified within 12 hours of signing up. Contact support if you need help reactivating it.", u.Email),
					}); err != nil {
						slog.Error("failed to send unverified account suspension email", "user_id", u.ID, "error", err)
					}
				}
			}

			slog.Info("disabled unverified accounts",
				"count", len(res.Users),
				"revoked_sessions", len(res.RevokedTokenHashes),
				"cutoff", cutoff,
			)
			return nil
		},
	}
}
