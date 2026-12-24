package http_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
	"github.com/vivek6201/biolynq/internal/models"
	redirectsvc "github.com/vivek6201/biolynq/internal/services/redirect"
)

type spyHTTPPublisher struct {
	mu     sync.Mutex
	events []models.RawClickEvent
}

func (s *spyHTTPPublisher) PublishClickBatch(_ context.Context, events []models.RawClickEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, events...)
	return nil
}

func TestRedirectHTTPRoutes(t *testing.T) {
	ctx := context.Background()
	shortRepo := &stubHTTPShortLinkRepo{byID: map[uuid.UUID]*models.ShortLink{}, byCode: map[string]*models.ShortLink{}}
	bioRepo := &stubHTTPBioLinkRepo{byID: map[uuid.UUID]*models.BioLink{}, shortRepo: shortRepo}
	pub := &spyHTTPPublisher{}

	_ = shortRepo.Create(ctx, &models.ShortLink{
		UserID:    uuid.New(),
		Code:      "go26",
		TargetURL: "https://example.com/target",
		IsActive:  true,
	})
	bio := &models.BioLink{
		ProfileID: uuid.New(),
		Title:     "Blog",
		URL:       "https://example.com/blog",
		IsActive:  true,
	}
	_ = bioRepo.Create(ctx, bio)

	redirectSvc := redirectsvc.NewRedirectService(shortRepo, bioRepo, nil, pub)
	app := router.New(router.Dependencies{
		Health:   handler.NewHealthHandler(nil, nil),
		Redirect: handler.NewRedirectHandler(redirectSvc),
	})

	// 1. Short link redirect -> 302 + Location + Cache-Control: no-store
	req := httptest.NewRequest(http.MethodGet, "/s/go26?utm_source=twitter", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET /s/go26: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusFound)
	}
	if loc := resp.Header.Get("Location"); loc != "https://example.com/target" {
		t.Fatalf("Location = %q, want https://example.com/target", loc)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", cc)
	}

	// 2. Bio link redirect -> 302
	bioResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/l/"+bio.ID.String(), nil))
	if err != nil {
		t.Fatalf("GET /l/:id: %v", err)
	}
	_ = bioResp.Body.Close()
	if bioResp.StatusCode != http.StatusFound {
		t.Fatalf("bio status = %d, want %d", bioResp.StatusCode, http.StatusFound)
	}

	redirectSvc.Close()

	if len(pub.events) != 2 {
		t.Fatalf("expected 2 published click events, got %+v", pub.events)
	}
	foundTwitter := false
	for _, ev := range pub.events {
		if ev.TargetType == models.AnalyticsTargetShortLink && ev.UTMSource == "twitter" {
			foundTwitter = true
		}
	}
	if !foundTwitter {
		t.Fatalf("expected short_link event with utm_source=twitter, got %+v", pub.events)
	}

	// 3. Unknown short code -> 404
	missResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/s/unknown999", nil))
	if err != nil {
		t.Fatalf("GET /s/unknown999: %v", err)
	}
	_ = missResp.Body.Close()
	if missResp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing status = %d, want %d", missResp.StatusCode, http.StatusNotFound)
	}
}
