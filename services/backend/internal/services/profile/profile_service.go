package profile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

const (
	publicProfileCacheTTL    = 5 * time.Minute
	publicProfileNegativeTTL = 60 * time.Second
)

// UpdateProfileInput holds optional fields for updating a creator's profile.
type UpdateProfileInput struct {
	Username    *string         `json:"username" validate:"omitempty,username"`
	DisplayName *string         `json:"display_name" validate:"omitempty,min=1,max=120"`
	Bio         *string         `json:"bio" validate:"omitempty,max=500"`
	AvatarURL   *string         `json:"avatar_url" validate:"omitempty,max=2048"`
	ThemeConfig json.RawMessage `json:"theme_config"`
	IsPublished *bool           `json:"is_published"`
}

// UsernameAvailability describes whether a profile username can be claimed.
type UsernameAvailability struct {
	Username  string `json:"username"`
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

var usernameRegex = regexp.MustCompile(`^[a-z0-9_-]{3,32}$`)

// PublicBioLink is the public-facing projection of an active bio link.
type PublicBioLink struct {
	ID             uuid.UUID       `json:"id"`
	Title          string          `json:"title"`
	URL            string          `json:"url"`
	ThumbnailURL   string          `json:"thumbnail_url,omitempty"`
	Position       int             `json:"position"`
	IsPinned       bool            `json:"is_pinned"`
	ShortCode      string          `json:"short_code,omitempty"`
	DeepLinkConfig json.RawMessage `json:"deep_link_config,omitempty"`
}

// PublicProfile is the public-facing projection of a published bio page.
type PublicProfile struct {
	ID          uuid.UUID       `json:"id"`
	OwnerUserID uuid.UUID       `json:"-"` // kept in cache for profile_view telemetry; never exposed in JSON
	Username    string          `json:"username"`
	DisplayName string          `json:"display_name"`
	Bio         string          `json:"bio"`
	AvatarURL   string          `json:"avatar_url"`
	ThemeConfig json.RawMessage `json:"theme_config"`
	Links       []PublicBioLink `json:"links"`
}

var freeThemePresets = map[string]struct{}{
	"midnight": {},
	"noir":     {},
	"minimal":  {},
	"paper":    {},
	"sunset":   {},
	"bento":    {},
}

// ProfileService manages creator profile reads, updates, and public bio caching.
type ProfileService struct {
	profiles        profilerepo.Repository
	cache           *cache.Cache
	keys            cache.Keys
	publicAssetBase string
	entitlements    shared.UserEntitlementResolver
}

// NewProfileService constructs a ProfileService.
func NewProfileService(profiles profilerepo.Repository, cacheStore *cache.Cache) *ProfileService {
	return &ProfileService{
		profiles: profiles,
		cache:    cacheStore,
	}
}

// WithEntitlements enables DB-driven plan feature gating for themes, custom backgrounds, and branding.
func (s *ProfileService) WithEntitlements(fn shared.UserEntitlementResolver) *ProfileService {
	s.entitlements = fn
	return s
}

// WithPublicAssetBaseURL trusts avatar URLs hosted under the configured object storage
// public base URL (e.g., local RustFS http://localhost:9000/biolynq-uploads in dev).
func (s *ProfileService) WithPublicAssetBaseURL(baseURL string) *ProfileService {
	s.publicAssetBase = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return s
}

// ListPublishedUsernames returns published usernames and update times for sitemap.xml generation.
func (s *ProfileService) ListPublishedUsernames(ctx context.Context, limit int) ([]profilerepo.PublishedProfileEntry, error) {
	return s.profiles.ListPublishedUsernames(ctx, limit)
}

// CheckUsernameAvailable validates username format and checks availability against the profiles table.
func (s *ProfileService) CheckUsernameAvailable(ctx context.Context, rawUsername string) (*UsernameAvailability, error) {
	username := strings.ToLower(strings.TrimSpace(rawUsername))
	if !usernameRegex.MatchString(username) {
		return &UsernameAvailability{
			Username:  username,
			Available: false,
			Reason:    "username must be 3-32 lowercase letters, numbers, _ or -",
		}, nil
	}

	exists, err := s.profiles.ExistsByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if exists {
		return &UsernameAvailability{
			Username:  username,
			Available: false,
			Reason:    "username is already taken",
		}, nil
	}
	return &UsernameAvailability{
		Username:  username,
		Available: true,
	}, nil
}

// GetMyProfile returns the authenticated user's profile.
func (s *ProfileService) GetMyProfile(ctx context.Context, userID uuid.UUID) (*models.Profile, error) {
	profile, err := s.profiles.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrProfileNotFound
		}
		return nil, err
	}
	return profile, nil
}

// UpdateMyProfile validates and applies partial profile updates, invalidating public cache.
func (s *ProfileService) UpdateMyProfile(ctx context.Context, userID uuid.UUID, in UpdateProfileInput) (*models.Profile, error) {
	if in.Username != nil {
		u := strings.ToLower(strings.TrimSpace(*in.Username))
		in.Username = &u
	}
	if in.DisplayName != nil {
		d := strings.TrimSpace(*in.DisplayName)
		in.DisplayName = &d
	}
	if in.Bio != nil {
		b := strings.TrimSpace(*in.Bio)
		in.Bio = &b
	}
	if in.AvatarURL != nil {
		a := strings.TrimSpace(*in.AvatarURL)
		in.AvatarURL = &a
	}

	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}

	if in.AvatarURL != nil && *in.AvatarURL != "" {
		if err := shared.ValidateAssetURL(*in.AvatarURL, s.publicAssetBase); err != nil {
			return nil, fmt.Errorf("%w: avatar_url must be a valid http or https URL", shared.ErrInvalidInput)
		}
	}

	if len(in.ThemeConfig) > 0 && !json.Valid(in.ThemeConfig) {
		return nil, fmt.Errorf("%w: theme_config must be valid JSON", shared.ErrInvalidInput)
	}

	profile, err := s.profiles.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrProfileNotFound
		}
		return nil, err
	}

	oldUsername := profile.Username

	if in.Username != nil && *in.Username != profile.Username {
		exists, err := s.profiles.ExistsByUsername(ctx, *in.Username)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, shared.ErrUsernameNotAvailable
		}
		profile.Username = *in.Username
	}
	if in.DisplayName != nil {
		profile.DisplayName = *in.DisplayName
	}
	if in.Bio != nil {
		profile.Bio = *in.Bio
	}
	if in.AvatarURL != nil {
		profile.AvatarURL = *in.AvatarURL
	}
	if len(in.ThemeConfig) > 0 {
		if err := s.enforceThemeEntitlements(ctx, userID, profile.ThemeConfig, in.ThemeConfig); err != nil {
			return nil, err
		}
		profile.ThemeConfig = in.ThemeConfig
	}
	if in.IsPublished != nil {
		profile.IsPublished = *in.IsPublished
	}

	if err := s.profiles.Update(ctx, profile); err != nil {
		if errors.Is(err, dberr.ErrConflict) {
			return nil, shared.ErrUsernameNotAvailable
		}
		return nil, err
	}

	s.invalidatePublicCache(ctx, oldUsername, profile.Username)
	return profile, nil
}

// cachedPublicProfile includes owner_user_id so Redis cache hits still support profile_view telemetry
// without ever leaking owner_user_id in public HTTP JSON responses.
type cachedPublicProfile struct {
	PublicProfile
	OwnerUserID uuid.UUID `json:"owner_user_id"`
}

// GetPublicProfile returns a published bio page by username, using cache + singleflight when configured.
func (s *ProfileService) GetPublicProfile(ctx context.Context, username string) (*PublicProfile, error) {
	normalized := strings.ToLower(strings.TrimSpace(username))
	if normalized == "" {
		return nil, shared.ErrProfileNotFound
	}

	loader := func(loadCtx context.Context) (cachedPublicProfile, error) {
		profile, err := s.profiles.FindPublicByUsername(loadCtx, normalized)
		if err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return cachedPublicProfile{}, cache.ErrCacheNotFound
			}
			return cachedPublicProfile{}, err
		}
		pub := toPublicProfile(profile)
		return cachedPublicProfile{
			PublicProfile: pub,
			OwnerUserID:   pub.OwnerUserID,
		}, nil
	}

	var out cachedPublicProfile
	var err error
	if s.cache != nil {
		key := s.keys.Build("pub", "profile", normalized)
		out, err = cache.GetOrSet(ctx, s.cache, key, publicProfileCacheTTL, publicProfileNegativeTTL, loader)
	} else {
		out, err = loader(ctx)
	}
	if err != nil {
		if errors.Is(err, cache.ErrCacheNotFound) {
			return nil, shared.ErrProfileNotFound
		}
		return nil, err
	}
	result := out.PublicProfile
	result.OwnerUserID = out.OwnerUserID
	if s.entitlements != nil && result.OwnerUserID != uuid.Nil {
		if ent, entErr := s.entitlements(ctx, result.OwnerUserID); entErr == nil && ent != nil {
			result.ThemeConfig = maskThemeForEntitlements(result.ThemeConfig, ent)
		}
	}
	return &result, nil
}

// maskThemeForEntitlements hides paid visual perks (hide_branding, custom_bg, non-free presets)
// on public bio pages once a creator's paid plan expires, without erasing their saved preferences.
func maskThemeForEntitlements(raw json.RawMessage, ent *shared.EntitlementsSnapshot) json.RawMessage {
	if len(raw) == 0 || ent == nil {
		return raw
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return raw
	}
	changed := false
	if preset, ok := cfg["preset"].(string); ok {
		norm := strings.ToLower(strings.TrimSpace(preset))
		if _, isFree := freeThemePresets[norm]; !isFree && norm != "" && !ent.Has("all_themes") {
			cfg["preset"] = "midnight"
			changed = true
		}
	}
	if bg, ok := cfg["background_image"].(string); ok && strings.TrimSpace(bg) != "" && !ent.Has("custom_bg") {
		delete(cfg, "background_image")
		changed = true
	}
	if hide, ok := cfg["hide_branding"].(bool); ok && hide && !ent.Has("hide_branding") {
		cfg["hide_branding"] = false
		changed = true
	}
	if !changed {
		return raw
	}
	out, err := json.Marshal(cfg)
	if err != nil {
		return raw
	}
	return out
}

func (s *ProfileService) enforceThemeEntitlements(ctx context.Context, userID uuid.UUID, existingRaw, nextRaw json.RawMessage) error {
	if s.entitlements == nil {
		return nil
	}
	var next struct {
		Preset          string `json:"preset"`
		BackgroundImage string `json:"background_image"`
		HideBranding    bool   `json:"hide_branding"`
	}
	if err := json.Unmarshal(nextRaw, &next); err != nil {
		return nil
	}
	var prev struct {
		Preset          string `json:"preset"`
		BackgroundImage string `json:"background_image"`
		HideBranding    bool   `json:"hide_branding"`
	}
	if len(existingRaw) > 0 {
		_ = json.Unmarshal(existingRaw, &prev)
	}

	nextPreset := strings.ToLower(strings.TrimSpace(next.Preset))
	prevPreset := strings.ToLower(strings.TrimSpace(prev.Preset))
	needsThemeCheck := nextPreset != "" && nextPreset != prevPreset
	if needsThemeCheck {
		if _, isFree := freeThemePresets[nextPreset]; isFree {
			needsThemeCheck = false
		}
	}
	nextBG := strings.TrimSpace(next.BackgroundImage)
	prevBG := strings.TrimSpace(prev.BackgroundImage)
	needsBGCheck := nextBG != "" && nextBG != prevBG
	needsBrandingCheck := next.HideBranding && !prev.HideBranding

	if !needsThemeCheck && !needsBGCheck && !needsBrandingCheck {
		return nil
	}

	ent, err := s.entitlements(ctx, userID)
	if err != nil {
		return err
	}
	if needsThemeCheck && !ent.Has("all_themes") {
		return fmt.Errorf("%w: premium themes require an upgraded plan", shared.ErrPlanFeatureRequired)
	}
	if needsBGCheck && !ent.Has("custom_bg") {
		return fmt.Errorf("%w: custom backgrounds require an upgraded plan", shared.ErrPlanFeatureRequired)
	}
	if needsBrandingCheck && !ent.Has("hide_branding") {
		return fmt.Errorf("%w: hiding BioLynq branding requires the Pro plan", shared.ErrPlanFeatureRequired)
	}
	return nil
}

func (s *ProfileService) invalidatePublicCache(ctx context.Context, usernames ...string) {
	if s.cache == nil {
		return
	}
	seen := make(map[string]struct{}, len(usernames))
	keysToDelete := make([]string, 0, len(usernames))
	for _, u := range usernames {
		u = strings.ToLower(strings.TrimSpace(u))
		if u == "" {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		keysToDelete = append(keysToDelete, s.keys.Build("pub", "profile", u))
	}
	_ = s.cache.Delete(ctx, keysToDelete...)
}

func toPublicProfile(p *models.Profile) PublicProfile {
	links := make([]PublicBioLink, 0, len(p.BioLinks))
	for _, l := range p.BioLinks {
		item := PublicBioLink{
			ID:             l.ID,
			Title:          l.Title,
			URL:            l.URL,
			ThumbnailURL:   l.ThumbnailURL,
			Position:       l.Position,
			IsPinned:       l.IsPinned,
			DeepLinkConfig: l.DeepLinkConfig,
		}
		if l.ShortLink != nil && l.ShortLink.IsActive {
			item.ShortCode = l.ShortLink.Code
		}
		links = append(links, item)
	}

	theme := p.ThemeConfig
	if len(theme) == 0 {
		theme = json.RawMessage(`{}`)
	}

	return PublicProfile{
		ID:          p.ID,
		OwnerUserID: p.UserID,
		Username:    p.Username,
		DisplayName: p.DisplayName,
		Bio:         p.Bio,
		AvatarURL:   p.AvatarURL,
		ThemeConfig: theme,
		Links:       links,
	}
}
