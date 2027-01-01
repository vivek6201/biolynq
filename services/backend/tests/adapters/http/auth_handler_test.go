package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
	"github.com/vivek6201/biolynq/internal/models"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/utils"
)

type stubUserRepo struct {
	byEmail map[string]*models.User
	byID    map[uuid.UUID]*models.User
}

func (s *stubUserRepo) UpdatePasswordHash(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}
func (s *stubUserRepo) MarkEmailVerified(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (s *stubUserRepo) SoftDeleteAccount(_ context.Context, userID uuid.UUID, _ *models.AccountDeletionEvent) (*authrepo.SoftDeleteResult, error) {
	u, ok := s.byID[userID]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	res := &authrepo.SoftDeleteResult{}
	if u.Profile != nil {
		res.Username = u.Profile.Username
	}
	delete(s.byID, userID)
	delete(s.byEmail, strings.ToLower(u.Email))
	return res, nil
}

func (s *stubUserRepo) SuspendUnverifiedBefore(_ context.Context, _, _ time.Time) (*authrepo.SuspendedUnverifiedResult, error) {
	return &authrepo.SuspendedUnverifiedResult{}, nil
}

func (s *stubUserRepo) CreateWithProfile(_ context.Context, u *models.User, p *models.Profile) error {
	u.ID = uuid.New()
	p.ID = uuid.New()
	p.UserID = u.ID
	u.Profile = p
	s.byEmail[u.Email] = u
	s.byID[u.ID] = u
	return nil
}

func (s *stubUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	u, ok := s.byEmail[email]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	return u, nil
}

func (s *stubUserRepo) FindByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	u, ok := s.byID[id]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	return u, nil
}

type stubSessionRepo struct {
	byHash map[string]*models.Session
}

func (s *stubSessionRepo) Create(_ context.Context, sess *models.Session) error {
	sess.ID = uuid.New()
	s.byHash[sess.TokenHash] = sess
	return nil
}

func (s *stubSessionRepo) FindByTokenHash(_ context.Context, h string) (*models.Session, error) {
	sess, ok := s.byHash[h]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	return sess, nil
}

func (s *stubSessionRepo) Touch(_ context.Context, _ uuid.UUID, _ time.Time) error { return nil }

func (s *stubSessionRepo) RevokeByTokenHash(_ context.Context, h string, at time.Time) error {
	if sess, ok := s.byHash[h]; ok {
		sess.RevokedAt = &at
	}
	return nil
}

func (s *stubSessionRepo) ListActiveByUser(_ context.Context, _ uuid.UUID, _ time.Time) ([]models.Session, error) {
	return nil, nil
}

func (s *stubSessionRepo) RevokeByIDAndUser(_ context.Context, _, _ uuid.UUID, _ time.Time) (string, error) {
	return "", nil
}

func (s *stubSessionRepo) RevokeAllExceptByUser(_ context.Context, _, _ uuid.UUID, _ time.Time) ([]string, error) {
	return nil, nil
}

func (s *stubSessionRepo) RevokeAllByUser(_ context.Context, uid uuid.UUID, at time.Time) ([]string, error) {
	var out []string
	for h, sess := range s.byHash {
		if sess.UserID == uid && sess.RevokedAt == nil {
			sess.RevokedAt = &at
			out = append(out, h)
		}
	}
	return out, nil
}

func TestAuthHTTPRoutes(t *testing.T) {
	uRepo := &stubUserRepo{byEmail: map[string]*models.User{}, byID: map[uuid.UUID]*models.User{}}
	sRepo := &stubSessionRepo{byHash: map[string]*models.Session{}}
	authSvc := authsvc.NewAuthService(uRepo, sRepo, nil, nil)

	app := router.New(router.Dependencies{
		Health:      handler.NewHealthHandler(nil, nil),
		Auth:        handler.NewAuthHandler(authSvc),
		AuthService: authSvc,
	})

	// 1. Register
	regBody, _ := json.Marshal(map[string]any{
		"email":          "creator@biolynq.app",
		"password":       "password123",
		"username":       "creator1",
		"accepted_terms": true,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/register", bytes.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("register app.Test: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	var sidCookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == middleware.UserSessionCookie {
			sidCookie = c
		}
	}
	if sidCookie == nil || sidCookie.Value == "" || !sidCookie.HttpOnly {
		t.Fatalf("expected HttpOnly %s cookie, got %+v", middleware.UserSessionCookie, sidCookie)
	}

	// 2. GET /v1/auth/me with session cookie
	meReq := httptest.NewRequest(http.MethodGet, "/v1/auth/me", nil)
	meReq.AddCookie(sidCookie)
	meResp, err := app.Test(meReq)
	if err != nil {
		t.Fatalf("me app.Test: %v", err)
	}
	defer func() { _ = meResp.Body.Close() }()

	if meResp.StatusCode != http.StatusOK {
		t.Fatalf("/v1/auth/me status = %d, want %d", meResp.StatusCode, http.StatusOK)
	}

	var env utils.APIResponse[authsvc.UserPrincipal]
	if err := json.NewDecoder(meResp.Body).Decode(&env); err != nil {
		t.Fatalf("decode /me: %v", err)
	}
	if !env.Success || env.Data.Username != "creator1" || env.ResponseID == "" {
		t.Fatalf("unexpected /me envelope: %+v", env)
	}

	// 3. DELETE /v1/auth/account without auth returns 401
	unauthDelResp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/v1/auth/account", nil))
	if err != nil {
		t.Fatalf("unauth delete: %v", err)
	}
	_ = unauthDelResp.Body.Close()
	if unauthDelResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth delete status = %d, want 401", unauthDelResp.StatusCode)
	}

	// 4. DELETE /v1/auth/account with wrong confirmation returns 400
	badDelBody, _ := json.Marshal(map[string]any{"confirmation": "delete"})
	badDelReq := httptest.NewRequest(http.MethodDelete, "/v1/auth/account", bytes.NewReader(badDelBody))
	badDelReq.Header.Set("Content-Type", "application/json")
	badDelReq.AddCookie(sidCookie)
	badDelResp, err := app.Test(badDelReq)
	if err != nil {
		t.Fatalf("bad delete: %v", err)
	}
	_ = badDelResp.Body.Close()
	if badDelResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad confirmation delete status = %d, want 400", badDelResp.StatusCode)
	}

	// 5. DELETE /v1/auth/account with DELETE succeeds and invalidates session
	okDelBody, _ := json.Marshal(map[string]any{"confirmation": "DELETE", "reason": "done testing"})
	okDelReq := httptest.NewRequest(http.MethodDelete, "/v1/auth/account", bytes.NewReader(okDelBody))
	okDelReq.Header.Set("Content-Type", "application/json")
	okDelReq.AddCookie(sidCookie)
	okDelResp, err := app.Test(okDelReq)
	if err != nil {
		t.Fatalf("ok delete: %v", err)
	}
	defer func() { _ = okDelResp.Body.Close() }()
	if okDelResp.StatusCode != http.StatusOK {
		t.Fatalf("delete status = %d, want 200", okDelResp.StatusCode)
	}

	// 6. GET /v1/auth/me after delete returns 401
	afterMeReq := httptest.NewRequest(http.MethodGet, "/v1/auth/me", nil)
	afterMeReq.AddCookie(sidCookie)
	afterMeResp, err := app.Test(afterMeReq)
	if err != nil {
		t.Fatalf("afterMe: %v", err)
	}
	_ = afterMeResp.Body.Close()
	if afterMeResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("/v1/auth/me after delete status = %d, want 401", afterMeResp.StatusCode)
	}
}
