package http_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/oauth"
)

type fakeOAuthProvider struct{}

func (f fakeOAuthProvider) Name() string { return "google" }
func (f fakeOAuthProvider) AuthURL(state string) string {
	return "https://accounts.example.com/auth?state=" + url.QueryEscape(state)
}
func (f fakeOAuthProvider) Exchange(_ context.Context, _ string) (*oauth.Profile, error) {
	return &oauth.Profile{
		Provider:       "google",
		ProviderUserID: "uid-1",
		Email:          "creator@example.com",
		EmailVerified:  true,
		Name:           "Creator",
	}, nil
}

func cookieByName(resp *http.Response, name string) *http.Cookie {
	for _, c := range resp.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestOAuthBeginNextCookie(t *testing.T) {
	reg := oauth.NewRegistry()
	reg.Register(fakeOAuthProvider{})
	h := handler.NewOAuthHandler(reg, nil, "https://www.biolynq.in")

	app := fiber.New()
	app.Get("/v1/auth/oauth/:provider", h.Begin)

	t.Run("valid internal checkout path is persisted", func(t *testing.T) {
		target := "/checkout?plan=pro&duration=12"
		req := httptest.NewRequest(http.MethodGet, "/v1/auth/oauth/google?next="+url.QueryEscape(target), nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		if resp.StatusCode != http.StatusFound {
			t.Fatalf("expected 302, got %d", resp.StatusCode)
		}
		if c := cookieByName(resp, "biolynq_oauth_state"); c == nil || c.Value == "" || !c.HttpOnly {
			t.Fatalf("expected HttpOnly biolynq_oauth_state cookie, got %+v", c)
		}
		nextCookie := cookieByName(resp, "biolynq_oauth_next")
		if nextCookie == nil || nextCookie.Value != target || !nextCookie.HttpOnly {
			t.Fatalf("expected HttpOnly biolynq_oauth_next=%q, got %+v", target, nextCookie)
		}
	})

	unsafeTargets := []string{
		"https://evil.com",
		"//evil.com/phish",
		"/\\evil.com",
		"checkout?plan=pro",
	}
	for _, bad := range unsafeTargets {
		t.Run("rejects unsafe next="+bad, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/auth/oauth/google?next="+url.QueryEscape(bad), nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			if resp.StatusCode != http.StatusFound {
				t.Fatalf("expected 302, got %d", resp.StatusCode)
			}
			nextCookie := cookieByName(resp, "biolynq_oauth_next")
			if nextCookie != nil && nextCookie.Value != "" {
				t.Fatalf("expected unsafe next %q to be cleared/omitted, got %q", bad, nextCookie.Value)
			}
		})
	}
}
