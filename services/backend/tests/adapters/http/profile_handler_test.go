package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
	"github.com/vivek6201/biolynq/internal/models"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	profilesvc "github.com/vivek6201/biolynq/internal/services/profile"
	"github.com/vivek6201/biolynq/internal/utils"
)

type stubHTTPProfileRepo struct {
	byUserID   map[uuid.UUID]*models.Profile
	byUsername map[string]*models.Profile
}

func (s *stubHTTPProfileRepo) ExistsByUsername(_ context.Context, username string) (bool, error) {
	_, ok := s.byUsername[username]
	return ok, nil
}

func (s *stubHTTPProfileRepo) FindByUserID(_ context.Context, uid uuid.UUID) (*models.Profile, error) {
	p, ok := s.byUserID[uid]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (s *stubHTTPProfileRepo) FindPublicByUsername(_ context.Context, username string) (*models.Profile, error) {
	p, ok := s.byUsername[username]
	if !ok || !p.IsPublished {
		return nil, dberr.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (s *stubHTTPProfileRepo) ListPublishedUsernames(_ context.Context, _ int) ([]profilerepo.PublishedProfileEntry, error) {
	return nil, nil
}

func (s *stubHTTPProfileRepo) Update(_ context.Context, profile *models.Profile) error {
	s.byUserID[profile.UserID] = profile
	s.byUsername[profile.Username] = profile
	return nil
}

func TestProfileHTTPRoutes(t *testing.T) {
	uRepo := &stubUserRepo{byEmail: map[string]*models.User{}, byID: map[uuid.UUID]*models.User{}}
	sRepo := &stubSessionRepo{byHash: map[string]*models.Session{}}
	pRepo := &stubHTTPProfileRepo{
		byUserID:   map[uuid.UUID]*models.Profile{},
		byUsername: map[string]*models.Profile{},
	}

	authSvc := authsvc.NewAuthService(uRepo, sRepo, pRepo, nil)
	profileSvc := profilesvc.NewProfileService(pRepo, nil)

	app := router.New(router.Dependencies{
		Health:      handler.NewHealthHandler(nil, nil),
		Auth:        handler.NewAuthHandler(authSvc),
		Profile:     handler.NewProfileHandler(profileSvc),
		AuthService: authSvc,
	})

	// 1. Unauthenticated GET /v1/profile returns 401
	unauthResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/v1/profile", nil))
	if err != nil {
		t.Fatalf("unauth app.Test: %v", err)
	}
	_ = unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth status = %d, want %d", unauthResp.StatusCode, http.StatusUnauthorized)
	}

	// 2. Register user & capture session cookie, then seed profile in stubHTTPProfileRepo
	regBody, _ := json.Marshal(map[string]any{
		"email":          "bio@biolynq.app",
		"password":       "password123",
		"username":       "biocreator",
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
	user, _ := uRepo.FindByEmail(context.Background(), "bio@biolynq.app")
	pRepo.byUserID[user.ID] = user.Profile
	pRepo.byUsername[user.Profile.Username] = user.Profile

	// 3. PATCH /v1/profile
	patchBody, _ := json.Marshal(map[string]string{
		"display_name": "Bio Creator",
		"bio":          "Welcome to my links",
	})
	patchReq := httptest.NewRequest(http.MethodPatch, "/v1/profile", bytes.NewReader(patchBody))
	patchReq.Header.Set("Content-Type", "application/json")
	patchReq.AddCookie(sidCookie)
	patchResp, err := app.Test(patchReq)
	if err != nil {
		t.Fatalf("patch profile: %v", err)
	}
	defer func() { _ = patchResp.Body.Close() }()
	if patchResp.StatusCode != http.StatusOK {
		t.Fatalf("patch status = %d, want %d", patchResp.StatusCode, http.StatusOK)
	}

	// 4. Public GET /v1/public/profiles/biocreator
	pubResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/v1/public/profiles/biocreator", nil))
	if err != nil {
		t.Fatalf("public profile: %v", err)
	}
	defer func() { _ = pubResp.Body.Close() }()
	if pubResp.StatusCode != http.StatusOK {
		t.Fatalf("public status = %d, want %d", pubResp.StatusCode, http.StatusOK)
	}

	var pubEnv utils.APIResponse[profilesvc.PublicProfile]
	if err := json.NewDecoder(pubResp.Body).Decode(&pubEnv); err != nil {
		t.Fatalf("decode public: %v", err)
	}
	if !pubEnv.Success || pubEnv.Data.DisplayName != "Bio Creator" || pubEnv.Data.Bio != "Welcome to my links" {
		t.Fatalf("unexpected public envelope: %+v", pubEnv)
	}

	// 5. Missing public profile returns 404
	missResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/v1/public/profiles/doesnotexist", nil))
	if err != nil {
		t.Fatalf("missing profile: %v", err)
	}
	_ = missResp.Body.Close()
	if missResp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing status = %d, want %d", missResp.StatusCode, http.StatusNotFound)
	}
}
