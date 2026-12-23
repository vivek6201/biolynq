package redis_test

import (
	"testing"

	"github.com/google/uuid"

	redisadapter "github.com/vivek6201/biolynq/internal/adapters/redis"
)

func TestKeys(t *testing.T) {
	var k redisadapter.Keys
	uid := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	if got, want := k.Build("forms", uid, "sub:1"), "bl:v1:forms:11111111-1111-1111-1111-111111111111:sub_1"; got != want {
		t.Fatalf("Build = %q, want %q", got, want)
	}
	if got, want := k.BuildWithParams(map[string]string{"tz": "UTC", "range": "7d"}, "analytics", "overview"), "bl:v1:analytics:overview?range=7d&tz=UTC"; got != want {
		t.Fatalf("BuildWithParams = %q, want %q", got, want)
	}

	h1 := k.Hash("http", "GET", "/v1/links?a=1")
	h2 := k.Hash("http", "GET", "/v1/links?a=1")
	if h1 != h2 || len(h1) == 0 {
		t.Fatalf("Hash not deterministic: %q vs %q", h1, h2)
	}
}
