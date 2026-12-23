package services

import (
	"context"
	"encoding/json"
	"time"

	redisadapter "github.com/vivek6201/biolynq/internal/adapters/redis"
)

func readCachedJSON[T any](ctx context.Context, cache redisadapter.Store, key string) (*T, bool) {
	if cache == nil {
		return nil, false
	}
	raw, err := cache.Get(ctx, key)
	if err != nil {
		return nil, false
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, false
	}
	return &out, true
}

func writeCachedJSON[T any](ctx context.Context, cache redisadapter.Store, key string, val *T, ttl time.Duration) {
	if cache == nil || ttl <= 0 || val == nil {
		return
	}
	if raw, err := json.Marshal(val); err == nil {
		_ = cache.Set(ctx, key, raw, ttl)
	}
}
