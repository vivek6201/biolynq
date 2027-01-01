package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/services/shortener"
	"github.com/vivek6201/biolynq/internal/shared"
)

type fakeShortLinkRepo struct {
	byID   map[uuid.UUID]*models.ShortLink
	byCode map[string]*models.ShortLink
}

func newFakeShortLinkRepo() *fakeShortLinkRepo {
	return &fakeShortLinkRepo{
		byID:   make(map[uuid.UUID]*models.ShortLink),
		byCode: make(map[string]*models.ShortLink),
	}
}

func (f *fakeShortLinkRepo) ExistsByCode(_ context.Context, code string) (bool, error) {
	_, ok := f.byCode[strings.ToLower(code)]
	return ok, nil
}

func (f *fakeShortLinkRepo) ListByUserID(_ context.Context, userID uuid.UUID) ([]models.ShortLink, error) {
	var out []models.ShortLink
	for _, sl := range f.byID {
		if sl.UserID == userID {
			out = append(out, *sl)
		}
	}
	return out, nil
}

func (f *fakeShortLinkRepo) FindByIDAndUser(_ context.Context, id, userID uuid.UUID) (*models.ShortLink, error) {
	sl, ok := f.byID[id]
	if !ok || sl.UserID != userID {
		return nil, dberr.ErrNotFound
	}
	cp := *sl
	return &cp, nil
}

func (f *fakeShortLinkRepo) FindByCode(_ context.Context, code string) (*models.ShortLink, error) {
	sl, ok := f.byCode[strings.ToLower(code)]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *sl
	return &cp, nil
}

func (f *fakeShortLinkRepo) Create(_ context.Context, sl *models.ShortLink) error {
	if _, exists := f.byCode[strings.ToLower(sl.Code)]; exists {
		return dberr.ErrConflict
	}
	if sl.ID == uuid.Nil {
		sl.ID = uuid.New()
	}
	cp := *sl
	f.byID[sl.ID] = &cp
	f.byCode[strings.ToLower(sl.Code)] = &cp
	return nil
}

func (f *fakeShortLinkRepo) CreateWithActiveLimit(ctx context.Context, sl *models.ShortLink, _ int) error {
	return f.Create(ctx, sl)
}

func (f *fakeShortLinkRepo) UpdateWithActiveLimit(ctx context.Context, sl *models.ShortLink, _ int) error {
	return f.Update(ctx, sl)
}

func (f *fakeShortLinkRepo) Update(_ context.Context, sl *models.ShortLink) error {
	if _, ok := f.byID[sl.ID]; !ok {
		return dberr.ErrNotFound
	}
	cp := *sl
	f.byID[sl.ID] = &cp
	f.byCode[strings.ToLower(sl.Code)] = &cp
	return nil
}

func (f *fakeShortLinkRepo) Delete(_ context.Context, id, userID uuid.UUID) error {
	sl, ok := f.byID[id]
	if !ok || sl.UserID != userID {
		return dberr.ErrNotFound
	}
	delete(f.byID, id)
	delete(f.byCode, strings.ToLower(sl.Code))
	return nil
}

type trackingCacheStore struct {
	deleted []string
}

func (t *trackingCacheStore) Get(context.Context, string) ([]byte, error) {
	return nil, errors.New("miss")
}
func (t *trackingCacheStore) Set(context.Context, string, []byte, time.Duration) error { return nil }
func (t *trackingCacheStore) Delete(_ context.Context, keys ...string) error {
	t.deleted = append(t.deleted, keys...)
	return nil
}
func (t *trackingCacheStore) DeletePrefix(context.Context, string) error { return nil }

func TestShortenerServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := newFakeShortLinkRepo()
	cache := &trackingCacheStore{}
	svc := shortener.NewShortenerService(repo, cache)
	userID := uuid.New()
	otherUser := uuid.New()

	// CheckAliasAvailable: invalid format
	av, err := svc.CheckAliasAvailable(ctx, "a!")
	if err != nil || av.Available {
		t.Fatalf("expected invalid alias to be unavailable: %+v err=%v", av, err)
	}

	// CheckAliasAvailable: reserved
	av, err = svc.CheckAliasAvailable(ctx, "admin")
	if err != nil || av.Available || av.Reason != "alias is reserved" {
		t.Fatalf("expected reserved alias rejection: %+v err=%v", av, err)
	}

	// CheckAliasAvailable: free
	av, err = svc.CheckAliasAvailable(ctx, "launch-2026")
	if err != nil || !av.Available {
		t.Fatalf("expected alias to be available: %+v err=%v", av, err)
	}

	// Create custom alias
	created, err := svc.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
		TargetURL: "https://biolynq.in/vivek6201",
		Alias:     "launch-2026",
	})
	if err != nil {
		t.Fatalf("CreateShortLink failed: %v", err)
	}
	if !created.IsCustomAlias || created.Code != "launch-2026" {
		t.Fatalf("unexpected created short link: %+v", created)
	}

	// Duplicate custom alias rejected
	if _, err := svc.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
		TargetURL: "https://example.com",
		Alias:     "LAUNCH-2026",
	}); !errors.Is(err, shared.ErrAliasNotAvailable) {
		t.Fatalf("expected ErrAliasNotAvailable, got %v", err)
	}

	// Invalid deep_link_config JSON rejected
	if _, err := svc.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
		TargetURL:      "https://example.com",
		DeepLinkConfig: json.RawMessage(`{bad`),
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for bad JSON, got %v", err)
	}

	// Auto Base62 code generation
	auto, err := svc.CreateShortLink(ctx, userID, shortener.CreateShortLinkInput{
		TargetURL: "https://example.com/docs",
	})
	if err != nil || auto.IsCustomAlias || len(auto.Code) != 7 {
		t.Fatalf("expected 7-char auto code, got %+v err=%v", auto, err)
	}

	// List
	list, err := svc.ListShortLinks(ctx, userID)
	if err != nil || len(list) != 2 {
		t.Fatalf("expected 2 short links, got %d err=%v", len(list), err)
	}

	// Update by non-owner fails
	inactive := false
	if _, err := svc.UpdateShortLink(ctx, otherUser, created.ID, shortener.UpdateShortLinkInput{
		IsActive: &inactive,
	}); !errors.Is(err, shared.ErrShortLinkNotFound) {
		t.Fatalf("expected ErrShortLinkNotFound for non-owner, got %v", err)
	}

	// Update by owner invalidates cache
	newURL := "https://biolynq.in/updated"
	updated, err := svc.UpdateShortLink(ctx, userID, created.ID, shortener.UpdateShortLinkInput{
		TargetURL: &newURL,
		IsActive:  &inactive,
	})
	if err != nil || updated.TargetURL != newURL || updated.IsActive {
		t.Fatalf("unexpected updated link: %+v err=%v", updated, err)
	}
	if len(cache.deleted) != 1 {
		t.Fatalf("expected 1 cache invalidation on update, got %v", cache.deleted)
	}

	// Delete by owner invalidates cache
	if err := svc.DeleteShortLink(ctx, userID, created.ID); err != nil {
		t.Fatalf("DeleteShortLink failed: %v", err)
	}
	if len(cache.deleted) != 2 {
		t.Fatalf("expected 2 cache invalidations after delete, got %v", cache.deleted)
	}
	if err := svc.DeleteShortLink(ctx, userID, created.ID); !errors.Is(err, shared.ErrShortLinkNotFound) {
		t.Fatalf("expected ErrShortLinkNotFound on second delete, got %v", err)
	}
}
