package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/storage"
	"github.com/vivek6201/biolynq/internal/services/auth"
)

type stubObjectStore struct {
	err error
}

func (s stubObjectStore) PresignPut(_ context.Context, key, _ string, _ time.Duration) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	return "https://s3.example.com/put/" + key, nil
}

func (s stubObjectStore) PublicURL(key string) string {
	return "https://media.biolynq.in/" + key
}

func (s stubObjectStore) Delete(_ context.Context, _ string) error {
	return nil
}

func newUploadTestApp(store storage.ObjectStore, withUser bool) *fiber.App {
	app := fiber.New()
	if withUser {
		uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
		app.Use(func(c *fiber.Ctx) error {
			c.Locals("user_principal", &auth.UserPrincipal{UserID: uid, Email: "u@biolynq.in"})
			return c.Next()
		})
	}
	h := handler.NewUploadHandler(store)
	app.Post("/v1/uploads/presign", h.Presign)
	return app
}

func postPresign(t *testing.T, app *fiber.App, payload map[string]any) *http.Response {
	t.Helper()
	b, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/v1/uploads/presign", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	return resp
}

func TestUploadPresign(t *testing.T) {
	t.Run("storage unavailable returns 503", func(t *testing.T) {
		resp := postPresign(t, newUploadTestApp(nil, true), map[string]any{
			"content_type": "image/png",
			"size_bytes":   1024,
			"purpose":      "avatar",
		})
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("got %d, want 503", resp.StatusCode)
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		resp := postPresign(t, newUploadTestApp(stubObjectStore{}, false), map[string]any{
			"content_type": "image/png",
			"size_bytes":   1024,
			"purpose":      "avatar",
		})
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("got %d, want 401", resp.StatusCode)
		}
	})

	t.Run("disallowed content type returns 400", func(t *testing.T) {
		resp := postPresign(t, newUploadTestApp(stubObjectStore{}, true), map[string]any{
			"content_type": "image/svg+xml",
			"size_bytes":   1024,
			"purpose":      "avatar",
		})
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("got %d, want 400", resp.StatusCode)
		}
	})

	t.Run("oversized avatar returns 400", func(t *testing.T) {
		resp := postPresign(t, newUploadTestApp(stubObjectStore{}, true), map[string]any{
			"content_type": "image/png",
			"size_bytes":   3 * 1024 * 1024,
			"purpose":      "avatar",
		})
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("got %d, want 400", resp.StatusCode)
		}
	})

	t.Run("presign failure returns 500", func(t *testing.T) {
		resp := postPresign(t, newUploadTestApp(stubObjectStore{err: errors.New("s3 down")}, true), map[string]any{
			"content_type": "image/png",
			"size_bytes":   1024,
			"purpose":      "avatar",
		})
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("got %d, want 500", resp.StatusCode)
		}
	})

	t.Run("valid background gif succeeds", func(t *testing.T) {
		resp := postPresign(t, newUploadTestApp(stubObjectStore{}, true), map[string]any{
			"content_type": "image/gif",
			"size_bytes":   5 * 1024 * 1024,
			"purpose":      "background",
		})
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("got %d, want 200", resp.StatusCode)
		}
		var out struct {
			Data struct {
				Key       string `json:"key"`
				UploadURL string `json:"upload_url"`
				PublicURL string `json:"public_url"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if !strings.HasPrefix(out.Data.Key, "background/11111111-2222-3333-4444-555555555555/") || !strings.HasSuffix(out.Data.Key, ".gif") {
			t.Fatalf("unexpected object key: %q", out.Data.Key)
		}
		if !strings.HasPrefix(out.Data.PublicURL, "https://media.biolynq.in/") {
			t.Fatalf("unexpected public url: %q", out.Data.PublicURL)
		}
	})
}
