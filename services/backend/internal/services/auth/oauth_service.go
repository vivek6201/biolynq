package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/oauth"
	"github.com/vivek6201/biolynq/internal/models"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
)

// WithOAuthAccounts enables external OAuth account linking on AuthService.
func (s *AuthService) WithOAuthAccounts(repo authrepo.OAuthAccountRepository) *AuthService {
	s.oauthAccounts = repo
	return s
}

// LoginOrCreateOAuth signs in a user via an external OAuth identity, linking the identity
// to an existing account by email if present, or auto-provisioning a new account otherwise.
func (s *AuthService) LoginOrCreateOAuth(ctx context.Context, profile *oauth.Profile, meta ClientMeta) (*AuthResult, error) {
	if s.oauthAccounts == nil {
		return nil, fmt.Errorf("oauth account repository not configured")
	}
	if profile == nil || profile.Provider == "" || profile.ProviderUserID == "" || profile.Email == "" {
		return nil, fmt.Errorf("%w: incomplete oauth profile", shared.ErrInvalidInput)
	}

	emailAddr := strings.ToLower(strings.TrimSpace(profile.Email))
	now := time.Now().UTC()

	// 1. Existing linked OAuth identity
	if acct, err := s.oauthAccounts.FindByProviderAndID(ctx, profile.Provider, profile.ProviderUserID); err == nil {
		user, err := s.users.FindByID(ctx, acct.UserID)
		if err != nil {
			return nil, shared.ErrUnauthenticated
		}
		if user.Status != models.UserStatusActive {
			return nil, accountSuspendedError(user)
		}
		rawToken, expiresAt, err := s.issueSession(ctx, user, meta)
		if err != nil {
			return nil, err
		}
		return &AuthResult{User: user, RawToken: rawToken, ExpiresAt: expiresAt}, nil
	} else if !errors.Is(err, dberr.ErrNotFound) {
		return nil, err
	}

	// 2. Existing user matching verified email — link OAuth identity
	user, err := s.users.FindByEmail(ctx, emailAddr)
	if err != nil {
		if !errors.Is(err, dberr.ErrNotFound) {
			return nil, err
		}
		// 3. New account auto-provision
		user, err = s.provisionPasswordlessUser(ctx, emailAddr, now)
		if err != nil {
			return nil, err
		}
		if user.Profile != nil && (profile.Name != "" || profile.AvatarURL != "") {
			if profile.Name != "" {
				user.Profile.DisplayName = profile.Name
			}
			if profile.AvatarURL != "" {
				user.Profile.AvatarURL = profile.AvatarURL
			}
			if s.profiles != nil {
				if err := s.profiles.Update(ctx, user.Profile); err != nil {
					slog.Warn("failed to populate oauth profile details", "user_id", user.ID, "error", err)
				}
			}
		}
	} else {
		if user.Status != models.UserStatusActive {
			return nil, accountSuspendedError(user)
		}
		if profile.EmailVerified && user.EmailVerifiedAt == nil {
			if err := s.users.MarkEmailVerified(ctx, user.ID, now); err == nil {
				user.EmailVerifiedAt = &now
			}
		}
	}

	if err := s.oauthAccounts.Create(ctx, &models.OAuthAccount{
		UserID:         user.ID,
		Provider:       strings.ToLower(profile.Provider),
		ProviderUserID: profile.ProviderUserID,
		Email:          emailAddr,
	}); err != nil && !errors.Is(err, dberr.ErrConflict) {
		return nil, err
	}

	rawToken, expiresAt, err := s.issueSession(ctx, user, meta)
	if err != nil {
		return nil, err
	}
	return &AuthResult{User: user, RawToken: rawToken, ExpiresAt: expiresAt}, nil
}
