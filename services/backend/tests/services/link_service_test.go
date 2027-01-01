package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	linksvc "github.com/vivek6201/biolynq/internal/services/link"
	shortenersvc "github.com/vivek6201/biolynq/internal/services/shortener"
	"github.com/vivek6201/biolynq/internal/shared"
)

type stubShortLinkRepo struct {
	byID   map[uuid.UUID]*models.ShortLink
	byCode map[string]*models.ShortLink
}

func newStubShortLinkRepo() *stubShortLinkRepo {
	return &stubShortLinkRepo{
		byID:   make(map[uuid.UUID]*models.ShortLink),
		byCode: make(map[string]*models.ShortLink),
	}
}

func (s *stubShortLinkRepo) ExistsByCode(_ context.Context, code string) (bool, error) {
	_, ok := s.byCode[strings.ToLower(strings.TrimSpace(code))]
	return ok, nil
}

func (s *stubShortLinkRepo) ListByUserID(_ context.Context, userID uuid.UUID) ([]models.ShortLink, error) {
	var out []models.ShortLink
	for _, sl := range s.byID {
		if sl.UserID == userID {
			out = append(out, *sl)
		}
	}
	return out, nil
}

func (s *stubShortLinkRepo) FindByIDAndUser(_ context.Context, id, userID uuid.UUID) (*models.ShortLink, error) {
	sl, ok := s.byID[id]
	if !ok || sl.UserID != userID {
		return nil, dberr.ErrNotFound
	}
	cp := *sl
	return &cp, nil
}

func (s *stubShortLinkRepo) FindByCode(_ context.Context, code string) (*models.ShortLink, error) {
	sl, ok := s.byCode[strings.ToLower(strings.TrimSpace(code))]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *sl
	return &cp, nil
}

func (s *stubShortLinkRepo) Create(_ context.Context, sl *models.ShortLink) error {
	key := strings.ToLower(sl.Code)
	if _, ok := s.byCode[key]; ok {
		return dberr.ErrConflict
	}
	sl.ID = uuid.New()
	s.byID[sl.ID] = sl
	s.byCode[key] = sl
	return nil
}

func (s *stubShortLinkRepo) CreateWithActiveLimit(ctx context.Context, sl *models.ShortLink, _ int) error {
	return s.Create(ctx, sl)
}

func (s *stubShortLinkRepo) UpdateWithActiveLimit(ctx context.Context, sl *models.ShortLink, _ int) error {
	return s.Update(ctx, sl)
}

func (s *stubShortLinkRepo) Update(_ context.Context, sl *models.ShortLink) error {
	s.byID[sl.ID] = sl
	s.byCode[strings.ToLower(sl.Code)] = sl
	return nil
}

func (s *stubShortLinkRepo) Delete(_ context.Context, id, userID uuid.UUID) error {
	sl, ok := s.byID[id]
	if !ok || sl.UserID != userID {
		return dberr.ErrNotFound
	}
	delete(s.byID, id)
	delete(s.byCode, strings.ToLower(sl.Code))
	return nil
}

type stubBioLinkRepo struct {
	byID      map[uuid.UUID]*models.BioLink
	shortRepo *stubShortLinkRepo
}

func newStubBioLinkRepo(shortRepo *stubShortLinkRepo) *stubBioLinkRepo {
	return &stubBioLinkRepo{
		byID:      make(map[uuid.UUID]*models.BioLink),
		shortRepo: shortRepo,
	}
}

func (s *stubBioLinkRepo) ListByProfileID(_ context.Context, profileID uuid.UUID) ([]models.BioLink, error) {
	var out []models.BioLink
	for _, l := range s.byID {
		if l.ProfileID == profileID {
			out = append(out, *l)
		}
	}
	return out, nil
}

func (s *stubBioLinkRepo) CountByProfileID(_ context.Context, profileID uuid.UUID) (int64, error) {
	var c int64
	for _, l := range s.byID {
		if l.ProfileID == profileID {
			c++
		}
	}
	return c, nil
}

func (s *stubBioLinkRepo) FindByIDAndProfile(_ context.Context, id, profileID uuid.UUID) (*models.BioLink, error) {
	l, ok := s.byID[id]
	if !ok || l.ProfileID != profileID {
		return nil, dberr.ErrNotFound
	}
	cp := *l
	return &cp, nil
}

func (s *stubBioLinkRepo) FindActiveTargetByID(_ context.Context, id uuid.UUID) (*linkrepo.BioLinkTarget, error) {
	l, ok := s.byID[id]
	if !ok || !l.IsActive {
		return nil, dberr.ErrNotFound
	}
	return &linkrepo.BioLinkTarget{
		LinkID:      l.ID,
		OwnerUserID: l.ProfileID,
		URL:         l.URL,
		IsActive:    l.IsActive,
	}, nil
}

func (s *stubBioLinkRepo) Create(_ context.Context, l *models.BioLink) error {
	l.ID = uuid.New()
	s.byID[l.ID] = l
	return nil
}

func (s *stubBioLinkRepo) CreateWithShortLink(ctx context.Context, l *models.BioLink, sl *models.ShortLink) error {
	if err := s.shortRepo.Create(ctx, sl); err != nil {
		return err
	}
	l.ID = uuid.New()
	l.ShortLinkID = &sl.ID
	l.ShortLink = sl
	s.byID[l.ID] = l
	return nil
}

func (s *stubBioLinkRepo) CreateWithShortLinkLimit(ctx context.Context, l *models.BioLink, sl *models.ShortLink, _ int) error {
	return s.CreateWithShortLink(ctx, l, sl)
}

func (s *stubBioLinkRepo) Update(_ context.Context, l *models.BioLink) error {
	s.byID[l.ID] = l
	return nil
}

func (s *stubBioLinkRepo) Delete(_ context.Context, id, profileID uuid.UUID) error {
	l, ok := s.byID[id]
	if !ok || l.ProfileID != profileID {
		return dberr.ErrNotFound
	}
	delete(s.byID, id)
	return nil
}

func (s *stubBioLinkRepo) Reorder(_ context.Context, profileID uuid.UUID, orderedIDs []uuid.UUID) error {
	for idx, id := range orderedIDs {
		l, ok := s.byID[id]
		if !ok || l.ProfileID != profileID {
			return dberr.ErrNotFound
		}
		l.Position = idx
	}
	return nil
}

func TestShortenerAndLinkService(t *testing.T) {
	ctx := context.Background()
	profileRepo := newStubProfileRepo()
	uid := uuid.New()
	profileRepo.seed(&models.Profile{
		ID:          uuid.New(),
		UserID:      uid,
		Username:    "alexdev",
		DisplayName: "Alex",
		IsPublished: true,
	})

	shortRepo := newStubShortLinkRepo()
	bioRepo := newStubBioLinkRepo(shortRepo)
	shortenerSvc := shortenersvc.NewShortenerService(shortRepo, nil)
	linkSvc := linksvc.NewLinkService(bioRepo, profileRepo, shortenerSvc, nil)

	// 1. Unsafe URL rejected
	if _, err := linkSvc.CreateBioLink(ctx, uid, linksvc.CreateBioLinkInput{
		Title: "Bad",
		URL:   "javascript:alert(1)",
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for javascript URL, got %v", err)
	}

	// 2. BioLink without shortening
	l1, err := linkSvc.CreateBioLink(ctx, uid, linksvc.CreateBioLinkInput{
		Title: "Website",
		URL:   "https://alex.dev",
	})
	if err != nil || l1.ShortLinkID != nil || l1.Position != 0 {
		t.Fatalf("CreateBioLink plain: err=%v, link=%+v", err, l1)
	}

	// 3. BioLink WITH Shorten=true + custom Alias (delegates to ShortenerService)
	l2, err := linkSvc.CreateBioLink(ctx, uid, linksvc.CreateBioLinkInput{
		Title:   "Launch Promo",
		URL:     "https://alex.dev/launch",
		Shorten: true,
		Alias:   "launch26",
	})
	if err != nil || l2.ShortLinkID == nil || l2.ShortLink == nil || l2.ShortLink.Code != "launch26" {
		t.Fatalf("CreateBioLink shortened: err=%v, link=%+v", err, l2)
	}

	// 4. Alias check returns unavailable for "launch26" and available for "fresh99"
	availTaken, err := shortenerSvc.CheckAliasAvailable(ctx, "launch26")
	if err != nil || availTaken.Available {
		t.Fatalf("expected launch26 unavailable, got %+v (err=%v)", availTaken, err)
	}
	availFree, err := shortenerSvc.CheckAliasAvailable(ctx, "fresh99")
	if err != nil || !availFree.Available {
		t.Fatalf("expected fresh99 available, got %+v (err=%v)", availFree, err)
	}

	// 5. Duplicate alias returns ErrAliasNotAvailable
	if _, err := linkSvc.CreateBioLink(ctx, uid, linksvc.CreateBioLinkInput{
		Title:   "Dup",
		URL:     "https://alex.dev/dup",
		Shorten: true,
		Alias:   "launch26",
	}); !errors.Is(err, shared.ErrAliasNotAvailable) {
		t.Fatalf("expected ErrAliasNotAvailable, got %v", err)
	}

	// 6. Reorder links (rejects duplicates, succeeds on valid order)
	if err := linkSvc.ReorderBioLinks(ctx, uid, []uuid.UUID{l2.ID, l2.ID}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for duplicate reorder IDs, got %v", err)
	}
	if err := linkSvc.ReorderBioLinks(ctx, uid, []uuid.UUID{l2.ID, l1.ID}); err != nil {
		t.Fatalf("ReorderBioLinks: %v", err)
	}
	if bioRepo.byID[l2.ID].Position != 0 || bioRepo.byID[l1.ID].Position != 1 {
		t.Fatalf("unexpected positions after reorder: l2=%d, l1=%d", bioRepo.byID[l2.ID].Position, bioRepo.byID[l1.ID].Position)
	}
}
