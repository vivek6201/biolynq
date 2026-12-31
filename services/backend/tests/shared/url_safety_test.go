package shared_test

import (
	"errors"
	"testing"

	"github.com/vivek6201/biolynq/internal/shared"
)

func TestValidateTargetURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"valid https", "https://biolynq.in/vivek", false},
		{"valid http", "http://example.com/path?a=1", false},
		{"valid with whitespace", "  https://github.com/vivek6201  ", false},
		{"empty", "", true},
		{"whitespace only", "   ", true},
		{"invalid syntax", "not a url", true},
		{"javascript scheme", "javascript:alert(1)", true},
		{"ftp scheme", "ftp://example.com/file", true},
		{"file scheme", "file:///etc/passwd", true},
		{"localhost", "http://localhost:8080/healthz", true},
		{"dot local host", "http://printer.local/admin", true},
		{"loopback ipv4", "http://127.0.0.1:8080", true},
		{"loopback ipv6", "http://[::1]:8080", true},
		{"private 10.x", "http://10.0.0.5/internal", true},
		{"private 172.16.x", "http://172.16.0.10/secret", true},
		{"private 192.168.x", "http://192.168.1.1/router", true},
		{"link-local metadata", "http://169.254.169.254/latest/meta-data", true},
		{"unspecified 0.0.0.0", "http://0.0.0.0:8080", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := shared.ValidateTargetURL(tc.url)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got nil", tc.url)
				}
				if !errors.Is(err, shared.ErrInvalidInput) {
					t.Fatalf("expected ErrInvalidInput, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.url, err)
			}
		})
	}
}

func TestValidateAssetURL(t *testing.T) {
	localBase := "http://localhost:9000/biolynq-uploads"
	prodBase := "https://media.biolynq.in"

	t.Run("empty allowed", func(t *testing.T) {
		if err := shared.ValidateAssetURL("   ", localBase); err != nil {
			t.Fatalf("expected empty asset URL to be allowed, got %v", err)
		}
	})

	t.Run("allows configured local object storage base", func(t *testing.T) {
		err := shared.ValidateAssetURL(localBase+"/avatars/123.png", localBase+"/")
		if err != nil {
			t.Fatalf("expected local storage URL to be allowed, got %v", err)
		}
	})

	t.Run("allows configured prod CDN base", func(t *testing.T) {
		err := shared.ValidateAssetURL(prodBase+"/bg/hero.jpg", prodBase)
		if err != nil {
			t.Fatalf("expected prod CDN URL to be allowed, got %v", err)
		}
	})

	t.Run("rejects localhost outside configured base", func(t *testing.T) {
		err := shared.ValidateAssetURL("http://localhost:9001/admin", localBase)
		if !errors.Is(err, shared.ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("rejects javascript scheme even with matching prefix", func(t *testing.T) {
		err := shared.ValidateAssetURL("javascript://foo/bar", "javascript://foo")
		if !errors.Is(err, shared.ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("allows public https asset outside base", func(t *testing.T) {
		if err := shared.ValidateAssetURL("https://cdn.example.com/a.png", prodBase); err != nil {
			t.Fatalf("expected public https URL to be allowed, got %v", err)
		}
	})
}
