package http_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
)

func TestHealthLiveness(t *testing.T) {
	app := router.New(router.Dependencies{
		Health: handler.NewHealthHandler(nil, nil),
	})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test(/healthz) failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
}

func TestCSRFOriginCheck(t *testing.T) {
	app := router.New(router.Dependencies{
		Health:       handler.NewHealthHandler(nil, nil),
		AllowOrigins: "http://localhost:3000",
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin POST status = %d, want %d", resp.StatusCode, http.StatusForbidden)
	}
}
