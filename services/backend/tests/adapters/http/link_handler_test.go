package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	linksvc "github.com/vivek6201/biolynq/internal/services/link"
	shortenersvc "github.com/vivek6201/biolynq/internal/services/shortener"
	"github.com/vivek6201/biolynq/internal/utils"
)

type stubHTTPShortLinkRepo struct {
	byID   map[uuid.UUID]*models.ShortLink
	byCode map[string]*models.ShortLink
}

func (s *stubHTTPShortLinkRepo) ExistsByCode(_ context.Context, code string) (bool, error) {
	_, ok := s.byCode[strings.ToLower(strings.TrimSpace(code))]
	return ok, nil
}

func (s *stubHTTPShortLinkRepo) ListByUserID(_ context.Context, uid uuid.UUID) ([]models.ShortLink, error) {
	var out []models.ShortLink
	for _, sl := range s.byID {
		if sl.UserID == uid {
			out = append(out, *sl)
		}
	}
	return out, nil
}

func (s *stubHTTPShortLinkRepo) FindByIDAndUser(_ context.Context, id, uid uuid.UUID) (*models.ShortLink, error) {
	sl, ok := s.byID[id]
	if !ok || sl.UserID != uid {
		return nil, dberr.ErrNotFound
	}
	cp := *sl
	return &cp, nil
}

func (s *stubHTTPShortLinkRepo) FindByCode(_ context.Context, code string) (*models.ShortLink, error) {
	sl, ok := s.byCode[strings.ToLower(strings.TrimSpace(code))]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *sl
	return &cp, nil
}

func (s *stubHTTPShortLinkRepo) Create(_ context.Context, sl *models.ShortLink) error {
	sl.ID = uuid.New()
	s.byID[sl.ID] = sl
	s.byCode[strings.ToLower(sl.Code)] = sl
	return nil
}

func (s *stubHTTPShortLinkRepo) CreateWithActiveLimit(ctx context.Context, sl *models.ShortLink, _ int) error {
	return s.Create(ctx, sl)
}

func (s *stubHTTPShortLinkRepo) UpdateWithActiveLimit(ctx context.Context, sl *models.ShortLink, _ int) error {
	return s.Update(ctx, sl)
}

func (s *stubHTTPShortLinkRepo) Update(_ context.Context, sl *models.ShortLink) error {
	s.byID[sl.ID] = sl
	return nil
}

func (s *stubHTTPShortLinkRepo) Delete(_ context.Context, id, uid uuid.UUID) error {
	sl, ok := s.byID[id]
	if !ok || sl.UserID != uid {
		return dberr.ErrNotFound
	}
	delete(s.byID, id)
	delete(s.byCode, strings.ToLower(sl.Code))
	return nil
}

type stubHTTPBioLinkRepo struct {
	byID      map[uuid.UUID]*models.BioLink
	shortRepo *stubHTTPShortLinkRepo
}

func (s *stubHTTPBioLinkRepo) ListByProfileID(_ context.Context, pid uuid.UUID) ([]models.BioLink, error) {
	var out []models.BioLink
	for _, l := range s.byID {
		if l.ProfileID == pid {
			out = append(out, *l)
		}
	}
	return out, nil
}

func (s *stubHTTPBioLinkRepo) CountByProfileID(_ context.Context, pid uuid.UUID) (int64, error) {
	var c int64
	for _, l := range s.byID {
		if l.ProfileID == pid {
			c++
		}
	}
	return c, nil
}

func (s *stubHTTPBioLinkRepo) FindByIDAndProfile(_ context.Context, id, pid uuid.UUID) (*models.BioLink, error) {
	l, ok := s.byID[id]
	if !ok || l.ProfileID != pid {
		return nil, dberr.ErrNotFound
	}
	cp := *l
	return &cp, nil
}

func (s *stubHTTPBioLinkRepo) FindActiveTargetByID(_ context.Context, id uuid.UUID) (*linkrepo.BioLinkTarget, error) {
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

func (s *stubHTTPBioLinkRepo) Create(_ context.Context, l *models.BioLink) error {
	l.ID = uuid.New()
	s.byID[l.ID] = l
	return nil
}

func (s *stubHTTPBioLinkRepo) CreateWithShortLink(ctx context.Context, l *models.BioLink, sl *models.ShortLink) error {
	if err := s.shortRepo.Create(ctx, sl); err != nil {
		return err
	}
	l.ID = uuid.New()
	l.ShortLinkID = &sl.ID
	l.ShortLink = sl
	s.byID[l.ID] = l
	return nil
}

func (s *stubHTTPBioLinkRepo) CreateWithShortLinkLimit(ctx context.Context, l *models.BioLink, sl *models.ShortLink, _ int) error {
	return s.CreateWithShortLink(ctx, l, sl)
}

func (s *stubHTTPBioLinkRepo) Update(_ context.Context, l *models.BioLink) error {
	s.byID[l.ID] = l
	return nil
}

func (s *stubHTTPBioLinkRepo) Delete(_ context.Context, id, pid uuid.UUID) error {
	l, ok := s.byID[id]
	if !ok || l.ProfileID != pid {
		return dberr.ErrNotFound
	}
	delete(s.byID, id)
	return nil
}

func (s *stubHTTPBioLinkRepo) Reorder(_ context.Context, pid uuid.UUID, orderedIDs []uuid.UUID) error {
	for idx, id := range orderedIDs {
		l, ok := s.byID[id]
		if !ok || l.ProfileID != pid {
			return dberr.ErrNotFound
		}
		l.Position = idx
	}
	return nil
}

func TestLinkHTTPRoutes(t *testing.T) {
	uRepo := &stubUserRepo{byEmail: map[string]*models.User{}, byID: map[uuid.UUID]*models.User{}}
	sRepo := &stubSessionRepo{byHash: map[string]*models.Session{}}
	pRepo := &stubHTTPProfileRepo{byUserID: map[uuid.UUID]*models.Profile{}, byUsername: map[string]*models.Profile{}}
	shortRepo := &stubHTTPShortLinkRepo{byID: map[uuid.UUID]*models.ShortLink{}, byCode: map[string]*models.ShortLink{}}
	bioRepo := &stubHTTPBioLinkRepo{byID: map[uuid.UUID]*models.BioLink{}, shortRepo: shortRepo}

	authSvc := authsvc.NewAuthService(uRepo, sRepo, pRepo, nil)
	shortenerSvc := shortenersvc.NewShortenerService(shortRepo, nil)
	linkSvc := linksvc.NewLinkService(bioRepo, pRepo, shortenerSvc, nil)

	app := router.New(router.Dependencies{
		Health:      handler.NewHealthHandler(nil, nil),
		Auth:        handler.NewAuthHandler(authSvc),
		Link:        handler.NewLinkHandler(linkSvc, shortenerSvc),
		AuthService: authSvc,
	})

	// Register creator
	regBody, _ := json.Marshal(map[string]any{
		"email":          "links@biolynq.app",
		"password":       "password123",
		"username":       "linkcreator",
		"accepted_terms": true,
	})
	regReq := httptest.NewRequest(http.MethodPost, "/v1/auth/register", bytes.NewReader(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	regResp, err := app.Test(regReq)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	_ = regResp.Body.Close()

	var sidCookie *http.Cookie
	for _, c := range regResp.Cookies() {
		if c.Name == middleware.UserSessionCookie {
			sidCookie = c
		}
	}
	user, _ := uRepo.FindByEmail(context.Background(), "links@biolynq.app")
	pRepo.byUserID[user.ID] = user.Profile
	pRepo.byUsername[user.Profile.Username] = user.Profile

	// 1. POST /v1/links with shorten=true and alias
	createBody, _ := json.Marshal(map[string]any{
		"title":   "My Portfolio",
		"url":     "https://example.com/portfolio",
		"shorten": true,
		"alias":   "portfolio26",
	})
	createReq := httptest.NewRequest(http.MethodPost, "/v1/links", bytes.NewReader(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.AddCookie(sidCookie)
	createResp, err := app.Test(createReq)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}
	defer func() { _ = createResp.Body.Close() }()

	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("create link status = %d, want %d", createResp.StatusCode, http.StatusCreated)
	}

	var createdEnv utils.APIResponse[models.BioLink]
	if err := json.NewDecoder(createResp.Body).Decode(&createdEnv); err != nil {
		t.Fatalf("decode created link: %v", err)
	}
	if !createdEnv.Success || createdEnv.Data.ShortLink == nil || createdEnv.Data.ShortLink.Code != "portfolio26" {
		t.Fatalf("unexpected created link: %+v", createdEnv)
	}

	// 2. GET /v1/s/check-alias?code=portfolio26
	checkReq := httptest.NewRequest(http.MethodGet, "/v1/s/check-alias?code=portfolio26", nil)
	checkReq.AddCookie(sidCookie)
	checkResp, err := app.Test(checkReq)
	if err != nil {
		t.Fatalf("check-alias: %v", err)
	}
	defer func() { _ = checkResp.Body.Close() }()

	var checkEnv utils.APIResponse[shortenersvc.AliasAvailability]
	if err := json.NewDecoder(checkResp.Body).Decode(&checkEnv); err != nil {
		t.Fatalf("decode check-alias: %v", err)
	}
	if !checkEnv.Success || checkEnv.Data.Available {
		t.Fatalf("expected portfolio26 unavailable, got %+v", checkEnv)
	}
}
