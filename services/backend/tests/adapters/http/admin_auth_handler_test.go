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

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

type httpFakeAdminRepo struct {
	byID    map[uuid.UUID]*models.Admin
	byEmail map[string]*models.Admin
}

func (f *httpFakeAdminRepo) FindByEmail(_ context.Context, email string) (*models.Admin, error) {
	a, ok := f.byEmail[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *a
	return &cp, nil
}
func (f *httpFakeAdminRepo) FindByID(_ context.Context, id uuid.UUID) (*models.Admin, error) {
	a, ok := f.byID[id]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *a
	return &cp, nil
}
func (f *httpFakeAdminRepo) UpdateLastLogin(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *httpFakeAdminRepo) UpdatePassword(_ context.Context, id uuid.UUID, hash string) error {
	if a, ok := f.byID[id]; ok {
		a.PasswordHash = hash
		a.MustChangePassword = false
	}
	return nil
}

type httpFakeAdminSessionRepo struct {
	byHash map[string]*models.AdminSession
}

func (f *httpFakeAdminSessionRepo) Create(_ context.Context, s *models.AdminSession) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	cp := *s
	f.byHash[s.TokenHash] = &cp
	return nil
}
func (f *httpFakeAdminSessionRepo) FindByTokenHash(_ context.Context, hash string) (*models.AdminSession, error) {
	s, ok := f.byHash[hash]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *s
	return &cp, nil
}
func (f *httpFakeAdminSessionRepo) Touch(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *httpFakeAdminSessionRepo) RevokeByTokenHash(_ context.Context, hash string, at time.Time) error {
	if s, ok := f.byHash[hash]; ok {
		s.Revoked = true
		s.RevokedAt = &at
	}
	return nil
}
func (f *httpFakeAdminSessionRepo) RevokeAllByAdmin(context.Context, uuid.UUID, time.Time) ([]string, error) {
	return nil, nil
}

func TestAdminAuthHandlerEndpoints(t *testing.T) {
	pwHash, err := authsvc.HashPassword("AdminPass123!")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	admin := &models.Admin{
		ID:           uuid.New(),
		Email:        "root@biolynq.in",
		Name:         "Root",
		PasswordHash: pwHash,
		Role:         models.AdminRoleSuperAdmin,
		Status:       models.AdminStatusActive,
	}
	repo := &httpFakeAdminRepo{
		byID:    map[uuid.UUID]*models.Admin{admin.ID: admin},
		byEmail: map[string]*models.Admin{admin.Email: admin},
	}
	sessRepo := &httpFakeAdminSessionRepo{byHash: make(map[string]*models.AdminSession)}
	svc := authsvc.NewAdminAuthService(repo, sessRepo, nil)
	h := handler.NewAdminAuthHandler(svc)

	app := fiber.New()
	app.Post("/v1/admin/auth/login", h.Login)
	app.Get("/v1/admin/auth/me", middleware.RequireAdmin(svc), h.Me)
	app.Post("/v1/admin/auth/change-password", middleware.RequireAdmin(svc), h.ChangePassword)
	app.Post("/v1/admin/auth/logout", middleware.RequireAdmin(svc), h.Logout)

	// Unauthenticated /me returns 401
	resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/v1/admin/auth/me", nil))
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /me, got %d", resp.StatusCode)
	}

	// Bad login returns 401
	badBody, _ := json.Marshal(map[string]string{"email": admin.Email, "password": "wrong"})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/auth/login", bytes.NewReader(badBody))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on bad login, got %d", resp.StatusCode)
	}

	// Valid login issues cookie
	body, _ := json.Marshal(map[string]string{"email": admin.Email, "password": "AdminPass123!"})
	req = httptest.NewRequest(http.MethodPost, "/v1/admin/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d", resp.StatusCode)
	}
	var sessionCookie *http.Cookie
	for _, ck := range resp.Cookies() {
		if ck.Name == middleware.AdminSessionCookie {
			sessionCookie = ck
		}
	}
	if sessionCookie == nil || sessionCookie.Value == "" {
		t.Fatalf("expected %s cookie to be set", middleware.AdminSessionCookie)
	}

	// /me with cookie returns 200
	req = httptest.NewRequest(http.MethodGet, "/v1/admin/auth/me", nil)
	req.AddCookie(sessionCookie)
	resp, _ = app.Test(req)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /me with cookie, got %d", resp.StatusCode)
	}

	// /logout clears session
	req = httptest.NewRequest(http.MethodPost, "/v1/admin/auth/logout", nil)
	req.AddCookie(sessionCookie)
	resp, _ = app.Test(req)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", resp.StatusCode)
	}

	// /me after logout returns 401
	req = httptest.NewRequest(http.MethodGet, "/v1/admin/auth/me", nil)
	req.AddCookie(sessionCookie)
	resp, _ = app.Test(req)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", resp.StatusCode)
	}
}
