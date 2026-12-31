package http_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
)

func TestCSRFOriginCheckMatrix(t *testing.T) {
	app := fiber.New()
	app.Use(middleware.CSRFOriginCheck("https://biolynq.in, http://localhost:3000/"))
	app.Get("/data", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Post("/mutate", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	tests := []struct {
		name       string
		method     string
		path       string
		headers    map[string]string
		wantStatus int
	}{
		{"GET ignores foreign origin", http.MethodGet, "/data", map[string]string{"Origin": "https://evil.com"}, http.StatusOK},
		{"POST without origin/referer allowed", http.MethodPost, "/mutate", nil, http.StatusOK},
		{"POST with allowed origin", http.MethodPost, "/mutate", map[string]string{"Origin": "https://biolynq.in"}, http.StatusOK},
		{"POST with trailing-slash normalized allowed origin", http.MethodPost, "/mutate", map[string]string{"Origin": "http://localhost:3000/"}, http.StatusOK},
		{"POST with allowed referer", http.MethodPost, "/mutate", map[string]string{"Referer": "https://biolynq.in/dashboard/links"}, http.StatusOK},
		{"POST with disallowed origin blocked", http.MethodPost, "/mutate", map[string]string{"Origin": "https://evil.com"}, http.StatusForbidden},
		{"POST with disallowed referer blocked", http.MethodPost, "/mutate", map[string]string{"Referer": "https://evil.com/phish"}, http.StatusForbidden},
		{"POST with Bearer token bypasses CSRF", http.MethodPost, "/mutate", map[string]string{"Origin": "https://evil.com", "Authorization": "Bearer abc123"}, http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("got status %d, want %d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}
