package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
	"github.com/vivek6201/biolynq/internal/models"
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
}
