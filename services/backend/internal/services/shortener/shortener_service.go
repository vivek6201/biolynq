package shortener

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

const (
	base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	defaultCodeLen = 7
)

var aliasRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

var reservedShortCodes = map[string]struct{}{
	"api": {}, "admin": {}, "auth": {}, "healthz": {}, "readyz": {},
	"metrics": {}, "s": {}, "l": {}, "v1": {}, "login": {}, "register": {},
}

// CreateShortLinkInput holds fields to create a standalone short link.
type CreateShortLinkInput struct {
	TargetURL      string          `json:"target_url" validate:"required,max=2048"`
	Alias          string          `json:"alias" validate:"omitempty,min=3,max=32"`
	DeepLinkConfig json.RawMessage `json:"deep_link_config"`
	ExpiresAt      *time.Time      `json:"expires_at"`
}

// UpdateShortLinkInput holds partial updates for an existing short link.
type UpdateShortLinkInput struct {
	TargetURL      *string         `json:"target_url" validate:"omitempty,max=2048"`
	IsActive       *bool           `json:"is_active"`
	DeepLinkConfig json.RawMessage `json:"deep_link_config"`
	ExpiresAt      *time.Time      `json:"expires_at"`
	ClearExpiresAt bool            `json:"clear_expires_at"`
}

// AliasAvailability describes whether a custom alias can be claimed.
type AliasAvailability struct {
	Code      string `json:"code"`
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

// ShortenerService manages short links, custom aliases, and Base62 code generation.
// It is also invoked on demand by LinkService when a bio link enables shortening.
type ShortenerService struct {
	shortLinks   linkrepo.ShortLinkRepository
	cache        cache.Store
	keys         cache.Keys
	entitlements shared.UserEntitlementResolver
}

// NewShortenerService constructs a ShortenerService.
func NewShortenerService(shortLinks linkrepo.ShortLinkRepository, store cache.Store) *ShortenerService {
	return &ShortenerService{
		shortLinks: shortLinks,
		cache:      store,
	}
}

// WithEntitlements enables DB-driven plan limit and feature gating for short links.
func (s *ShortenerService) WithEntitlements(fn shared.UserEntitlementResolver) *ShortenerService {
	s.entitlements = fn
	return s
}

// CheckAliasAvailable validates format, reserved routes, and DB uniqueness for an alias.
func (s *ShortenerService) CheckAliasAvailable(ctx context.Context, rawCode string) (*AliasAvailability, error) {
	code := strings.TrimSpace(rawCode)
	if !aliasRegex.MatchString(code) {
		return &AliasAvailability{
			Code:      code,
			Available: false,
			Reason:    "alias must be 3-32 letters, numbers, _ or -",
		}, nil
	}
	if _, reserved := reservedShortCodes[strings.ToLower(code)]; reserved {
		return &AliasAvailability{
			Code:      code,
			Available: false,
			Reason:    "alias is reserved",
		}, nil
	}

	exists, err := s.shortLinks.ExistsByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if exists {
		return &AliasAvailability{
			Code:      code,
			Available: false,
			Reason:    "alias is already taken",
		}, nil
	}

	return &AliasAvailability{Code: code, Available: true}, nil
}

// BuildShortLink validates inputs and constructs a *models.ShortLink (without persisting it)
// so callers like LinkService can persist it inside a larger transaction.
func (s *ShortenerService) BuildShortLink(ctx context.Context, userID uuid.UUID, in CreateShortLinkInput) (*models.ShortLink, error) {
	in.TargetURL = strings.TrimSpace(in.TargetURL)
	in.Alias = strings.TrimSpace(in.Alias)

	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	if err := shared.ValidateTargetURL(in.TargetURL); err != nil {
		return nil, err
	}

	if s.entitlements != nil {
		ent, err := s.entitlements(ctx, userID)
		if err != nil {
			return nil, err
		}
		if in.Alias != "" && !ent.Has("custom_aliases") {
			return nil, fmt.Errorf("%w: custom short aliases require an upgraded plan", shared.ErrPlanFeatureRequired)
		}
		if in.ExpiresAt != nil && !ent.Has("link_expiration") {
			return nil, fmt.Errorf("%w: link expiration dates require an upgraded plan", shared.ErrPlanFeatureRequired)
		}
		if limit := ent.Limit("max_short_links"); limit >= 0 {
			existing, err := s.shortLinks.ListByUserID(ctx, userID)
			if err != nil {
				return nil, err
			}
			activeCount := 0
			for _, item := range existing {
				if item.IsActive {
					activeCount++
				}
			}
			if activeCount >= limit {
				return nil, fmt.Errorf("%w: maximum of %d active short links reached", shared.ErrPlanLimitReached, limit)
			}
		}
	}

	deepLink := in.DeepLinkConfig
	if len(deepLink) == 0 {
		deepLink = json.RawMessage(`{}`)
	} else if !json.Valid(deepLink) {
		return nil, fmt.Errorf("%w: deep_link_config must be valid JSON", shared.ErrInvalidInput)
	}

	var code string
	isCustom := false
	if in.Alias != "" {
		avail, err := s.CheckAliasAvailable(ctx, in.Alias)
		if err != nil {
			return nil, err
		}
		if !avail.Available {
			if avail.Reason == "alias is already taken" {
				return nil, shared.ErrAliasNotAvailable
			}
			return nil, fmt.Errorf("%w: %s", shared.ErrInvalidInput, avail.Reason)
		}
		code = avail.Code
		isCustom = true
	} else {
		generated, err := s.generateUniqueCode(ctx)
		if err != nil {
			return nil, err
		}
		code = generated
	}

	return &models.ShortLink{
		UserID:         userID,
		Code:           code,
		TargetURL:      in.TargetURL,
		IsCustomAlias:  isCustom,
		IsActive:       true,
		DeepLinkConfig: deepLink,
		ExpiresAt:      in.ExpiresAt,
	}, nil
}

// MaxActiveShortLinks returns the user's max_short_links quota (-1 for unlimited).
func (s *ShortenerService) MaxActiveShortLinks(ctx context.Context, userID uuid.UUID) (int, error) {
	if s.entitlements == nil {
		return -1, nil
	}
	ent, err := s.entitlements(ctx, userID)
	if err != nil {
		return -1, err
	}
	if limit := ent.Limit("max_short_links"); limit >= 0 {
		return limit, nil
	}
	return -1, nil
}

// CreateShortLink creates a standalone shortened URL, atomically enforcing max_short_links when configured.
func (s *ShortenerService) CreateShortLink(ctx context.Context, userID uuid.UUID, in CreateShortLinkInput) (*models.ShortLink, error) {
	sl, err := s.BuildShortLink(ctx, userID, in)
	if err != nil {
		return nil, err
	}

	maxActive, err := s.MaxActiveShortLinks(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err := s.shortLinks.CreateWithActiveLimit(ctx, sl, maxActive); err != nil {
		if errors.Is(err, dberr.ErrConflict) {
			return nil, shared.ErrAliasNotAvailable
		}
		return nil, err
	}
	return sl, nil
}

// ListShortLinks lists all short links owned by a user.
func (s *ShortenerService) ListShortLinks(ctx context.Context, userID uuid.UUID) ([]models.ShortLink, error) {
	return s.shortLinks.ListByUserID(ctx, userID)
}

// UpdateShortLink updates a short link and invalidates its redirect cache.
func (s *ShortenerService) UpdateShortLink(ctx context.Context, userID, linkID uuid.UUID, in UpdateShortLinkInput) (*models.ShortLink, error) {
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}

	sl, err := s.shortLinks.FindByIDAndUser(ctx, linkID, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrShortLinkNotFound
		}
		return nil, err
	}

	if in.TargetURL != nil {
		trimmed := strings.TrimSpace(*in.TargetURL)
		if err := shared.ValidateTargetURL(trimmed); err != nil {
			return nil, err
		}
		sl.TargetURL = trimmed
	}
	reactivating := false
	if in.IsActive != nil {
		// Prevent bypassing max_short_links via pause -> create -> re-enable.
		if *in.IsActive && !sl.IsActive && s.entitlements != nil {
			reactivating = true
		}
		sl.IsActive = *in.IsActive
	}
	if len(in.DeepLinkConfig) > 0 {
		if !json.Valid(in.DeepLinkConfig) {
			return nil, fmt.Errorf("%w: deep_link_config must be valid JSON", shared.ErrInvalidInput)
		}
		sl.DeepLinkConfig = in.DeepLinkConfig
	}
	if in.ClearExpiresAt {
		sl.ExpiresAt = nil
	} else if in.ExpiresAt != nil {
		if s.entitlements != nil {
			ent, err := s.entitlements(ctx, userID)
			if err != nil {
				return nil, err
			}
			if !ent.Has("link_expiration") {
				return nil, fmt.Errorf("%w: link expiration dates require an upgraded plan", shared.ErrPlanFeatureRequired)
			}
		}
		sl.ExpiresAt = in.ExpiresAt
	}

	if reactivating {
		maxActive, err := s.MaxActiveShortLinks(ctx, userID)
		if err != nil {
			return nil, err
		}
		if maxActive >= 0 {
			existing, err := s.shortLinks.ListByUserID(ctx, userID)
			if err != nil {
				return nil, err
			}
			activeCount := 0
			for _, item := range existing {
				if item.IsActive {
					activeCount++
				}
			}
			if activeCount >= maxActive {
				return nil, fmt.Errorf("%w: maximum of %d active short links reached", shared.ErrPlanLimitReached, maxActive)
			}
		}
		if err := s.shortLinks.UpdateWithActiveLimit(ctx, sl, maxActive); err != nil {
			return nil, err
		}
	} else {
		if err := s.shortLinks.Update(ctx, sl); err != nil {
			return nil, err
		}
	}
	s.invalidateCodeCache(ctx, sl.Code)
	return sl, nil
}

// DeleteShortLink deletes a short link owned by a user and purges its redirect cache.
func (s *ShortenerService) DeleteShortLink(ctx context.Context, userID, linkID uuid.UUID) error {
	sl, err := s.shortLinks.FindByIDAndUser(ctx, linkID, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrShortLinkNotFound
		}
		return err
	}
	if err := s.shortLinks.Delete(ctx, linkID, userID); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrShortLinkNotFound
		}
		return err
	}
	s.invalidateCodeCache(ctx, sl.Code)
	return nil
}

func (s *ShortenerService) generateUniqueCode(ctx context.Context) (string, error) {
	maxIdx := big.NewInt(int64(len(base62Alphabet)))
	for range 5 {
		buf := make([]byte, defaultCodeLen)
		for i := range buf {
			n, err := rand.Int(rand.Reader, maxIdx)
			if err != nil {
				return "", fmt.Errorf("generate short code: %w", err)
			}
			buf[i] = base62Alphabet[n.Int64()]
		}
		code := string(buf)
		exists, err := s.shortLinks.ExistsByCode(ctx, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", errors.New("failed to generate unique short code")
}

func (s *ShortenerService) invalidateCodeCache(ctx context.Context, code string) {
	if s.cache == nil || code == "" {
		return
	}
	_ = s.cache.Delete(ctx, s.keys.Build("redirect", "short", strings.ToLower(code)))
}
