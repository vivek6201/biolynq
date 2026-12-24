package shared

import (
	"context"
	"encoding/json"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
)

// ReadCachedJSON fetches and unmarshals a JSON-encoded value from the cache store.
func ReadCachedJSON[T any](ctx context.Context, store cache.Store, key string) (*T, bool) {
	if store == nil {
		return nil, false
	}
	raw, err := store.Get(ctx, key)
	if err != nil {
		return nil, false
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, false
	}
	return &out, true
}

// WriteCachedJSON marshals and stores a JSON-encoded value in the cache store with a TTL.
func WriteCachedJSON[T any](ctx context.Context, store cache.Store, key string, val *T, ttl time.Duration) {
	if store == nil || ttl <= 0 || val == nil {
		return
	}
	if raw, err := json.Marshal(val); err == nil {
		_ = store.Set(ctx, key, raw, ttl)
	}
}
