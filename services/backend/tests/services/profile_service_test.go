package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	profilesvc "github.com/vivek6201/biolynq/internal/services/profile"
	"github.com/vivek6201/biolynq/internal/shared"
)

type stubProfileRepo struct {
	byUserID   map[uuid.UUID]*models.Profile
	byUsername map[string]*models.Profile
}

func newStubProfileRepo() *stubProfileRepo {
	return &stubProfileRepo{
		byUserID:   make(map[uuid.UUID]*models.Profile),
		byUsername: make(map[string]*models.Profile),
	}
}

func (s *stubProfileRepo) seed(p *models.Profile) {
	s.byUserID[p.UserID] = p
	s.byUsername[p.Username] = p
}

func (s *stubProfileRepo) ExistsByUsername(_ context.Context, username string) (bool, error) {
	_, ok := s.byUsername[username]
	return ok, nil
}

func (s *stubProfileRepo) FindByUserID(_ context.Context, userID uuid.UUID) (*models.Profile, error) {
	p, ok := s.byUserID[userID]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (s *stubProfileRepo) FindPublicByUsername(_ context.Context, username string) (*models.Profile, error) {
	p, ok := s.byUsername[username]
	if !ok || !p.IsPublished {
		return nil, dberr.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (s *stubProfileRepo) ListPublishedUsernames(_ context.Context, _ int) ([]profilerepo.PublishedProfileEntry, error) {
	return nil, nil
}

func (s *stubProfileRepo) Update(_ context.Context, profile *models.Profile) error {
	for k, existing := range s.byUsername {
		if existing.ID == profile.ID {
			delete(s.byUsername, k)
			break
		}
	}
	s.byUserID[profile.UserID] = profile
	s.byUsername[profile.Username] = profile
	return nil
}

func TestProfileServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := newStubProfileRepo()

	uid1 := uuid.New()
	uid2 := uuid.New()
	repo.seed(&models.Profile{
		ID:          uuid.New(),
		UserID:      uid1,
		Username:    "alexdev",
		DisplayName: "Alex",
		IsPublished: true,
		BioLinks: []models.BioLink{
			{ID: uuid.New(), Title: "GitHub", URL: "https://github.com/alex", Position: 0, IsActive: true},
		},
	})
	repo.seed(&models.Profile{
		ID:          uuid.New(),
		UserID:      uid2,
		Username:    "takenname",
		DisplayName: "Taken",
		IsPublished: false,
	})

	svc := profilesvc.NewProfileService(repo, nil)

	// 1. GetMyProfile
	mine, err := svc.GetMyProfile(ctx, uid1)
	if err != nil || mine.Username != "alexdev" {
		t.Fatalf("GetMyProfile: err=%v, profile=%+v", err, mine)
	}

	// 2. UpdateMyProfile with taken username returns ErrUsernameNotAvailable
	taken := "takenname"
	if _, err := svc.UpdateMyProfile(ctx, uid1, profilesvc.UpdateProfileInput{Username: &taken}); !errors.Is(err, shared.ErrUsernameNotAvailable) {
		t.Fatalf("expected ErrUsernameNotAvailable, got %v", err)
	}

	// 3. Valid update
	newBio := "Building BioLynq"
	newName := "Alex Dev"
	theme := json.RawMessage(`{"bg":"#000"}`)
	updated, err := svc.UpdateMyProfile(ctx, uid1, profilesvc.UpdateProfileInput{
		DisplayName: &newName,
		Bio:         &newBio,
		ThemeConfig: theme,
	})
	if err != nil || updated.DisplayName != "Alex Dev" || updated.Bio != "Building BioLynq" {
		t.Fatalf("UpdateMyProfile: err=%v, updated=%+v", err, updated)
	}

	// 4. GetPublicProfile returns published profile + links
	pub, err := svc.GetPublicProfile(ctx, "alexdev")
	if err != nil || len(pub.Links) != 1 || pub.Links[0].Title != "GitHub" {
		t.Fatalf("GetPublicProfile: err=%v, pub=%+v", err, pub)
	}

	// 5. Unpublished profile returns ErrProfileNotFound
	if _, err := svc.GetPublicProfile(ctx, "takenname"); !errors.Is(err, shared.ErrProfileNotFound) {
		t.Fatalf("expected ErrProfileNotFound for unpublished profile, got %v", err)
	}
}
