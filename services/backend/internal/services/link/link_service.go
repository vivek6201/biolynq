package link

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	"github.com/vivek6201/biolynq/internal/services/shortener"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// CreateBioLinkInput holds fields to create a bio link, optionally converting it to a short link.
type CreateBioLinkInput struct {
	Title          string          `json:"title" validate:"required,min=1,max=160"`
	URL            string          `json:"url" validate:"required,max=2048"`
	ThumbnailURL   string          `json:"thumbnail_url" validate:"omitempty,max=2048"`
	Shorten        bool            `json:"shorten"`
	Alias          string          `json:"alias" validate:"omitempty,min=3,max=32"`
	IsPinned       bool            `json:"is_pinned"`
	DeepLinkConfig json.RawMessage `json:"deep_link_config"`
}

// UpdateBioLinkInput holds partial updates for an existing bio link.
type UpdateBioLinkInput struct {
	Title          *string         `json:"title" validate:"omitempty,min=1,max=160"`
	URL            *string         `json:"url" validate:"omitempty,max=2048"`
	ThumbnailURL   *string         `json:"thumbnail_url" validate:"omitempty,max=2048"`
	Shorten        *bool           `json:"shorten"`
	Alias          *string         `json:"alias" validate:"omitempty,min=3,max=32"`
	IsActive       *bool           `json:"is_active"`
	IsPinned       *bool           `json:"is_pinned"`
	DeepLinkConfig json.RawMessage `json:"deep_link_config"`
}

// LinkService manages creator bio links and delegates short-link creation to ShortenerService on demand.
type LinkService struct {
	bioLinks        linkrepo.BioLinkRepository
	profiles        profilerepo.Repository
	shortener       *shortener.ShortenerService
	cache           cache.Store
	keys            cache.Keys
	publicAssetBase string
}

// WithPublicAssetBaseURL trusts thumbnail URLs hosted under the configured object storage public base URL.
func (s *LinkService) WithPublicAssetBaseURL(baseURL string) *LinkService {
	s.publicAssetBase = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return s
}

// NewLinkService constructs a LinkService.
func NewLinkService(
	bioLinks linkrepo.BioLinkRepository,
	profiles profilerepo.Repository,
	shortenerSvc *shortener.ShortenerService,
	store cache.Store,
) *LinkService {
	return &LinkService{
		bioLinks:  bioLinks,
		profiles:  profiles,
		shortener: shortenerSvc,
		cache:     store,
	}
}

// ListBioLinks lists all bio links for the authenticated user's profile.
func (s *LinkService) ListBioLinks(ctx context.Context, userID uuid.UUID) ([]models.BioLink, error) {
	profile, err := s.profiles.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrProfileNotFound
		}
		return nil, err
	}
	return s.bioLinks.ListByProfileID(ctx, profile.ID)
}

// CreateBioLink creates a bio link and, when Shorten is true, calls ShortenerService
// to atomically create and attach a ShortLink.
func (s *LinkService) CreateBioLink(ctx context.Context, userID uuid.UUID, in CreateBioLinkInput) (*models.BioLink, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.URL = strings.TrimSpace(in.URL)
	in.ThumbnailURL = strings.TrimSpace(in.ThumbnailURL)
	in.Alias = strings.TrimSpace(in.Alias)

	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	if err := shared.ValidateTargetURL(in.URL); err != nil {
		return nil, err
	}
	if in.ThumbnailURL != "" {
		if err := shared.ValidateAssetURL(in.ThumbnailURL, s.publicAssetBase); err != nil {
			return nil, fmt.Errorf("%w: thumbnail_url must be a valid http or https URL", shared.ErrInvalidInput)
		}
	}

	deepLink := in.DeepLinkConfig
	if len(deepLink) == 0 {
		deepLink = json.RawMessage(`{}`)
	} else if !json.Valid(deepLink) {
		return nil, fmt.Errorf("%w: deep_link_config must be valid JSON", shared.ErrInvalidInput)
	}

	profile, err := s.profiles.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrProfileNotFound
		}
		return nil, err
	}

	count, err := s.bioLinks.CountByProfileID(ctx, profile.ID)
	if err != nil {
		return nil, err
	}

	link := &models.BioLink{
		ProfileID:      profile.ID,
		Title:          in.Title,
		URL:            in.URL,
		ThumbnailURL:   in.ThumbnailURL,
		Position:       int(count),
		IsActive:       true,
		IsPinned:       in.IsPinned,
		DeepLinkConfig: deepLink,
	}

	if in.Shorten {
		if s.shortener == nil {
			return nil, errors.New("shortener service unavailable")
		}
		shortLink, err := s.shortener.BuildShortLink(ctx, userID, shortener.CreateShortLinkInput{
			TargetURL:      in.URL,
			Alias:          in.Alias,
			DeepLinkConfig: deepLink,
		})
		if err != nil {
			return nil, err
		}
		maxActive, err := s.shortener.MaxActiveShortLinks(ctx, userID)
		if err != nil {
			return nil, err
		}
		if err := s.bioLinks.CreateWithShortLinkLimit(ctx, link, shortLink, maxActive); err != nil {
			if errors.Is(err, dberr.ErrConflict) {
				return nil, shared.ErrAliasNotAvailable
			}
			return nil, err
		}
	} else {
		if err := s.bioLinks.Create(ctx, link); err != nil {
			return nil, err
		}
	}

	s.invalidateProfileCache(ctx, profile.Username)
	return link, nil
}

// UpdateBioLink updates a bio link owned by the user and invalidates caches.
func (s *LinkService) UpdateBioLink(ctx context.Context, userID, linkID uuid.UUID, in UpdateBioLinkInput) (*models.BioLink, error) {
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}

	profile, err := s.profiles.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrProfileNotFound
		}
		return nil, err
	}

	link, err := s.bioLinks.FindByIDAndProfile(ctx, linkID, profile.ID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrBioLinkNotFound
		}
		return nil, err
	}

	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		if t == "" {
			return nil, fmt.Errorf("%w: title cannot be empty", shared.ErrInvalidInput)
		}
		link.Title = t
	}
	if in.URL != nil {
		u := strings.TrimSpace(*in.URL)
		if err := shared.ValidateTargetURL(u); err != nil {
			return nil, err
		}
		link.URL = u
	}
	if in.ThumbnailURL != nil {
		t := strings.TrimSpace(*in.ThumbnailURL)
		if t != "" {
			if err := shared.ValidateAssetURL(t, s.publicAssetBase); err != nil {
				return nil, fmt.Errorf("%w: thumbnail_url must be a valid http or https URL", shared.ErrInvalidInput)
			}
		}
		link.ThumbnailURL = t
	}
	if in.IsActive != nil {
		link.IsActive = *in.IsActive
	}
	if in.IsPinned != nil {
		link.IsPinned = *in.IsPinned
	}
	if len(in.DeepLinkConfig) > 0 {
		if !json.Valid(in.DeepLinkConfig) {
			return nil, fmt.Errorf("%w: deep_link_config must be valid JSON", shared.ErrInvalidInput)
		}
		link.DeepLinkConfig = in.DeepLinkConfig
	}

	if in.Shorten != nil && *in.Shorten && link.ShortLinkID == nil {
		if s.shortener == nil {
			return nil, errors.New("shortener service unavailable")
		}
		alias := ""
		if in.Alias != nil {
			alias = strings.TrimSpace(*in.Alias)
		}
		sl, err := s.shortener.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
			TargetURL:      link.URL,
			Alias:          alias,
			DeepLinkConfig: link.DeepLinkConfig,
		})
		if err != nil {
			return nil, err
		}
		link.ShortLinkID = &sl.ID
		link.ShortLink = sl
	}

	if err := s.bioLinks.Update(ctx, link); err != nil {
		return nil, err
	}

	s.invalidateProfileCache(ctx, profile.Username)
	s.invalidateBioRedirectCache(ctx, link.ID)
	return link, nil
}

// DeleteBioLink deletes a bio link owned by the user and invalidates caches.
func (s *LinkService) DeleteBioLink(ctx context.Context, userID, linkID uuid.UUID) error {
	profile, err := s.profiles.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrProfileNotFound
		}
		return err
	}

	if err := s.bioLinks.Delete(ctx, linkID, profile.ID); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrBioLinkNotFound
		}
		return err
	}

	s.invalidateProfileCache(ctx, profile.Username)
	s.invalidateBioRedirectCache(ctx, linkID)
	return nil
}

// ReorderBioLinks updates display positions for the user's bio links atomically.
func (s *LinkService) ReorderBioLinks(ctx context.Context, userID uuid.UUID, orderedIDs []uuid.UUID) error {
	if len(orderedIDs) == 0 {
		return fmt.Errorf("%w: link_ids cannot be empty", shared.ErrInvalidInput)
	}

	seen := make(map[uuid.UUID]struct{}, len(orderedIDs))
	for _, id := range orderedIDs {
		if _, dup := seen[id]; dup {
			return fmt.Errorf("%w: duplicate link id in reorder list", shared.ErrInvalidInput)
		}
		seen[id] = struct{}{}
	}

	profile, err := s.profiles.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrProfileNotFound
		}
		return err
	}

	if err := s.bioLinks.Reorder(ctx, profile.ID, orderedIDs); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrBioLinkNotFound
		}
		return err
	}

	s.invalidateProfileCache(ctx, profile.Username)
	return nil
}

func (s *LinkService) invalidateProfileCache(ctx context.Context, username string) {
	if s.cache == nil || username == "" {
		return
	}
	_ = s.cache.Delete(ctx, s.keys.Build("pub", "profile", strings.ToLower(username)))
}

func (s *LinkService) invalidateBioRedirectCache(ctx context.Context, linkID uuid.UUID) {
	if s.cache == nil {
		return
	}
	_ = s.cache.Delete(ctx, s.keys.Build("redirect", "bio", linkID.String()))
}
