package http_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	httpadapter "github.com/vivek6201/biolynq/internal/adapters/http"
)

func TestHealthLiveness(t *testing.T) {
	app := httpadapter.NewRouter(httpadapter.Dependencies{
		Health: httpadapter.NewHealthHandler(nil, nil),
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
}
