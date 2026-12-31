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
	analyticsrepo "github.com/vivek6201/biolynq/internal/repository/analytics"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	analyticssvc "github.com/vivek6201/biolynq/internal/services/analytics"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/utils"
)

type stubHTTPAnalyticsRepo struct{}

func (stubHTTPAnalyticsRepo) GetTargetSummaryAndSeries(_ context.Context, _ models.AnalyticsTargetType, _, _ uuid.UUID, _ analyticsrepo.DateRange) (analyticsrepo.SummaryStats, []analyticsrepo.TimeSeriesPoint, error) {
	return analyticsrepo.SummaryStats{TotalClicks: 7, UniqueVisitors: 4}, []analyticsrepo.TimeSeriesPoint{}, nil
}
func (stubHTTPAnalyticsRepo) GetTargetBreakdowns(_ context.Context, _ models.AnalyticsTargetType, _, _ uuid.UUID, _ analyticsrepo.BreakdownFilter) (analyticsrepo.Breakdowns, error) {
	return analyticsrepo.Breakdowns{}, nil
}
func (stubHTTPAnalyticsRepo) GetOwnerSummaryAndSeries(_ context.Context, _ uuid.UUID, _ analyticsrepo.DateRange) (analyticsrepo.SummaryStats, []analyticsrepo.TimeSeriesPoint, error) {
	return analyticsrepo.SummaryStats{TotalClicks: 10, UniqueVisitors: 6}, []analyticsrepo.TimeSeriesPoint{}, nil
}
func (stubHTTPAnalyticsRepo) GetOwnerBreakdowns(_ context.Context, _ uuid.UUID, _ analyticsrepo.BreakdownFilter) (analyticsrepo.Breakdowns, error) {
	return analyticsrepo.Breakdowns{}, nil
}
func (stubHTTPAnalyticsRepo) GetTopLinksByOwner(_ context.Context, _ uuid.UUID, _ analyticsrepo.DateRange, _ int) ([]analyticsrepo.TopLinkItem, error) {
	return []analyticsrepo.TopLinkItem{}, nil
}
func (stubHTTPAnalyticsRepo) GetAppSummaryAndSeries(_ context.Context, _ analyticsrepo.DateRange) (analyticsrepo.AppSummaryStats, []analyticsrepo.AppTimeSeriesPoint, error) {
	return analyticsrepo.AppSummaryStats{TotalShortLinkClicks: 55}, []analyticsrepo.AppTimeSeriesPoint{}, nil
}
func (stubHTTPAnalyticsRepo) GetAppBreakdowns(_ context.Context, _ analyticsrepo.BreakdownFilter) (analyticsrepo.Breakdowns, error) {
	return analyticsrepo.Breakdowns{}, nil
}
func (stubHTTPAnalyticsRepo) GetTopLinksGlobal(_ context.Context, _ analyticsrepo.DateRange, _ int) ([]analyticsrepo.TopLinkItem, error) {
	return []analyticsrepo.TopLinkItem{}, nil
}

type stubHTTPAdminRepo struct {
	admin *models.Admin
}

func (s *stubHTTPAdminRepo) FindByEmail(_ context.Context, email string) (*models.Admin, error) {
	if s.admin != nil && s.admin.Email == email {
		return s.admin, nil
	}
	return nil, dberr.ErrNotFound
}
func (s *stubHTTPAdminRepo) FindByID(_ context.Context, id uuid.UUID) (*models.Admin, error) {
	if s.admin != nil && s.admin.ID == id {
		return s.admin, nil
	}
	return nil, dberr.ErrNotFound
}
func (s *stubHTTPAdminRepo) UpdateLastLogin(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}
func (s *stubHTTPAdminRepo) UpdatePassword(_ context.Context, _ uuid.UUID, hash string) error {
	if s.admin != nil {
		s.admin.PasswordHash = hash
		s.admin.MustChangePassword = false
	}
	return nil
}

type stubHTTPAdminSessionRepo struct {
	byHash map[string]*models.AdminSession
}

func (s *stubHTTPAdminSessionRepo) Create(_ context.Context, sess *models.AdminSession) error {
	sess.ID = uuid.New()
	s.byHash[sess.TokenHash] = sess
	return nil
}
func (s *stubHTTPAdminSessionRepo) FindByTokenHash(_ context.Context, h string) (*models.AdminSession, error) {
	sess, ok := s.byHash[h]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	return sess, nil
}
func (s *stubHTTPAdminSessionRepo) Touch(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}
func (s *stubHTTPAdminSessionRepo) RevokeByTokenHash(_ context.Context, _ string, _ time.Time) error {
	return nil
}
func (s *stubHTTPAdminSessionRepo) RevokeAllByAdmin(_ context.Context, _ uuid.UUID, _ time.Time) ([]string, error) {
	return nil, nil
}

func TestAnalyticsHTTPRoutes(t *testing.T) {
	uRepo := &stubUserRepo{byEmail: map[string]*models.User{}, byID: map[uuid.UUID]*models.User{}}
	sRepo := &stubSessionRepo{byHash: map[string]*models.Session{}}
	pRepo := &stubHTTPProfileRepo{byUserID: map[uuid.UUID]*models.Profile{}, byUsername: map[string]*models.Profile{}}
	shortRepo := &stubHTTPShortLinkRepo{byID: map[uuid.UUID]*models.ShortLink{}, byCode: map[string]*models.ShortLink{}}
	bioRepo := &stubHTTPBioLinkRepo{byID: map[uuid.UUID]*models.BioLink{}, shortRepo: shortRepo}

	adminHash, _ := authsvc.HashPassword("adminpass123")
	adminRepo := &stubHTTPAdminRepo{admin: &models.Admin{
		ID:           uuid.New(),
		Email:        "admin@biolynq.app",
		Name:         "Admin",
		PasswordHash: adminHash,
		Role:         models.AdminRoleSuperAdmin,
		Status:       models.AdminStatusActive,
	}}
	adminSessRepo := &stubHTTPAdminSessionRepo{byHash: map[string]*models.AdminSession{}}

	authSvc := authsvc.NewAuthService(uRepo, sRepo, pRepo, nil)
	adminSvc := authsvc.NewAdminAuthService(adminRepo, adminSessRepo, nil)
	analyticsSvc := analyticssvc.NewAnalyticsService(stubHTTPAnalyticsRepo{}, pRepo, bioRepo, shortRepo, nil)

	app := router.New(router.Dependencies{
		Health:       handler.NewHealthHandler(nil, nil),
		Auth:         handler.NewAuthHandler(authSvc),
		AdminAuth:    handler.NewAdminAuthHandler(adminSvc),
		Analytics:    handler.NewAnalyticsHandler(analyticsSvc),
		AuthService:  authSvc,
		AdminService: adminSvc,
	})

	// 1. Unauthenticated creator route returns 401
	unauthResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/v1/analytics/overview", nil))
	if err != nil {
		t.Fatalf("unauth overview: %v", err)
	}
	_ = unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth overview status = %d, want 401", unauthResp.StatusCode)
	}

	// 2. Register user & fetch /v1/analytics/overview
	regBody, _ := json.Marshal(map[string]any{
		"email":          "stats@biolynq.app",
		"password":       "password123",
		"username":       "statscreator",
		"accepted_terms": true,
	})
	regReq := httptest.NewRequest(http.MethodPost, "/v1/auth/register", bytes.NewReader(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	regResp, err := app.Test(regReq)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	_ = regResp.Body.Close()

	var userCookie *http.Cookie
	for _, c := range regResp.Cookies() {
		if c.Name == middleware.UserSessionCookie {
			userCookie = c
		}
	}
	user, _ := uRepo.FindByEmail(context.Background(), "stats@biolynq.app")
	pRepo.byUserID[user.ID] = user.Profile
	pRepo.byUsername[user.Profile.Username] = user.Profile

	ovReq := httptest.NewRequest(http.MethodGet, "/v1/analytics/overview", nil)
	ovReq.AddCookie(userCookie)
	ovResp, err := app.Test(ovReq)
	if err != nil {
		t.Fatalf("GET /v1/analytics/overview: %v", err)
	}
	defer func() { _ = ovResp.Body.Close() }()
	if ovResp.StatusCode != http.StatusOK {
		t.Fatalf("overview status = %d, want 200", ovResp.StatusCode)
	}
	var ovEnv utils.APIResponse[analyticssvc.OwnerOverviewReport]
	if err := json.NewDecoder(ovResp.Body).Decode(&ovEnv); err != nil {
		t.Fatalf("decode overview: %v", err)
	}
	if !ovEnv.Success || ovEnv.Data.Summary.TotalClicks != 10 {
		t.Fatalf("unexpected overview envelope: %+v", ovEnv)
	}

	// 3. User cookie rejected on admin analytics route (401)
	adminDenyReq := httptest.NewRequest(http.MethodGet, "/v1/admin/analytics/overview", nil)
	adminDenyReq.AddCookie(userCookie)
	adminDenyResp, err := app.Test(adminDenyReq)
	if err != nil {
		t.Fatalf("admin deny: %v", err)
	}
	_ = adminDenyResp.Body.Close()
	if adminDenyResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("admin deny status = %d, want 401", adminDenyResp.StatusCode)
	}

	// 4. Admin login & fetch /v1/admin/analytics/overview
	loginBody, _ := json.Marshal(map[string]string{
		"email":    "admin@biolynq.app",
		"password": "adminpass123",
	})
	loginReq := httptest.NewRequest(http.MethodPost, "/v1/admin/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, err := app.Test(loginReq)
	if err != nil {
		t.Fatalf("admin login: %v", err)
	}
	_ = loginResp.Body.Close()

	var adminCookie *http.Cookie
	for _, c := range loginResp.Cookies() {
		if c.Name == middleware.AdminSessionCookie {
			adminCookie = c
		}
	}

	appReq := httptest.NewRequest(http.MethodGet, "/v1/admin/analytics/overview", nil)
	appReq.AddCookie(adminCookie)
	appResp, err := app.Test(appReq)
	if err != nil {
		t.Fatalf("GET /v1/admin/analytics/overview: %v", err)
	}
	defer func() { _ = appResp.Body.Close() }()
	if appResp.StatusCode != http.StatusOK {
		t.Fatalf("admin overview status = %d, want 200", appResp.StatusCode)
	}
	var appEnv utils.APIResponse[analyticssvc.AppOverviewReport]
	if err := json.NewDecoder(appResp.Body).Decode(&appEnv); err != nil {
		t.Fatalf("decode admin overview: %v", err)
	}
	if !appEnv.Success || appEnv.Data.Summary.TotalShortLinkClicks != 55 {
		t.Fatalf("unexpected admin overview envelope: %+v", appEnv)
	}
}
