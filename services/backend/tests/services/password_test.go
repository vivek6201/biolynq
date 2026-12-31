package services_test

import (
	"strings"
	"testing"

	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := authsvc.HashPassword("StrongP@ssword123")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("expected argon2id prefix, got %q", hash)
	}

	ok, err := authsvc.VerifyPassword("StrongP@ssword123", hash)
	if err != nil || !ok {
		t.Fatalf("expected password verification to succeed, ok=%v err=%v", ok, err)
	}

	ok, err = authsvc.VerifyPassword("WrongPassword", hash)
	if err != nil || ok {
		t.Fatalf("expected wrong password to fail cleanly, ok=%v err=%v", ok, err)
	}

	// Each hash must use a random salt
	hash2, err := authsvc.HashPassword("StrongP@ssword123")
	if err != nil {
		t.Fatalf("second HashPassword failed: %v", err)
	}
	if hash == hash2 {
		t.Fatalf("expected distinct salted hashes for identical password")
	}

	// Malformed hashes must error cleanly
	if _, err := authsvc.VerifyPassword("pw", "not-a-valid-hash"); err == nil {
		t.Fatalf("expected error on malformed hash")
	}
	if _, err := authsvc.VerifyPassword("pw", "$argon2id$v=19$bad$salt$hash"); err == nil {
		t.Fatalf("expected error on invalid params")
	}
}

func TestGenerateAndHashSessionToken(t *testing.T) {
	raw1, hash1, err := authsvc.GenerateSessionToken()
	if err != nil {
		t.Fatalf("GenerateSessionToken failed: %v", err)
	}
	raw2, hash2, err := authsvc.GenerateSessionToken()
	if err != nil {
		t.Fatalf("second GenerateSessionToken failed: %v", err)
	}
	if raw1 == "" || len(hash1) != 64 {
		t.Fatalf("unexpected token/hash length: raw=%d hash=%d", len(raw1), len(hash1))
	}
	if raw1 == raw2 || hash1 == hash2 {
		t.Fatalf("expected unique session tokens")
	}
	if authsvc.HashToken(raw1) != hash1 {
		t.Fatalf("HashToken did not match returned digest")
	}
}
