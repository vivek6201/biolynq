package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const notFoundSentinel = "__BIOLYNQ_NOT_FOUND__"

// ErrCacheNotFound indicates a negatively cached missing resource.
var ErrCacheNotFound = errors.New("cache: resource not found")

// Store defines the application-wide data caching contract.
type Store interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, val []byte, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
	DeletePrefix(ctx context.Context, prefix string) error
}

// Cache provides Redis-backed caching with singleflight coalescing and negative caching.
type Cache struct {
	rdb   *goredis.Client
	group singleflight.Group
}

// NewCache creates a Cache backed by the Redis Client.
func NewCache(client *Client) *Cache {
	return &Cache{rdb: client.Raw}
}

// Get retrieves raw bytes from Redis. Returns goredis.Nil on miss.
func (c *Cache) Get(ctx context.Context, key string) ([]byte, error) {
	return c.rdb.Get(ctx, key).Bytes()
}

// Set stores raw bytes with a TTL.
func (c *Cache) Set(ctx context.Context, key string, val []byte, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, val, ttl).Err()
}

// Delete removes one or more keys from Redis.
func (c *Cache) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return c.rdb.Del(ctx, keys...).Err()
}

// DeletePrefix deletes all keys matching prefix using non-blocking SCAN.
func (c *Cache) DeletePrefix(ctx context.Context, prefix string) error {
	var cursor uint64
	pattern := prefix + "*"

	for {
		keys, nextCursor, err := c.rdb.Scan(ctx, cursor, pattern, 200).Result()
		if err != nil {
			return fmt.Errorf("scan prefix %q: %w", prefix, err)
		}
		if len(keys) > 0 {
			if err := c.rdb.Unlink(ctx, keys...).Err(); err != nil {
				return fmt.Errorf("unlink keys for prefix %q: %w", prefix, err)
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}

// GetOrSet fetches a JSON-encoded value from cache, or populates it once via loader
// using singleflight to prevent cache stampedes. If loader returns ErrCacheNotFound,
// a short negative-cache marker is stored for negTTL.
func GetOrSet[T any](
	ctx context.Context,
	c *Cache,
	key string,
	ttl time.Duration,
	negTTL time.Duration,
	loader func(ctx context.Context) (T, error),
) (T, error) {
	var zero T

	if raw, err := c.rdb.Get(ctx, key).Bytes(); err == nil {
		if string(raw) == notFoundSentinel {
			return zero, ErrCacheNotFound
		}
		var out T
		if err := json.Unmarshal(raw, &out); err == nil {
			return out, nil
		}
	}

	v, err, _ := c.group.Do(key, func() (any, error) {
		// Re-check cache inside singleflight in case another caller just populated it.
		if raw, err := c.rdb.Get(ctx, key).Bytes(); err == nil {
			if string(raw) == notFoundSentinel {
				return nil, ErrCacheNotFound
			}
			var out T
			if err := json.Unmarshal(raw, &out); err == nil {
				return out, nil
			}
		}

		// Detach cancellation so one disconnected caller does not abort waiters on the same key.
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		loaded, loadErr := loader(loadCtx)
		if loadErr != nil {
			if errors.Is(loadErr, ErrCacheNotFound) && negTTL > 0 {
				_ = c.rdb.Set(loadCtx, key, []byte(notFoundSentinel), negTTL).Err()
			}
			return nil, loadErr
		}

		encoded, err := json.Marshal(loaded)
		if err != nil {
			return nil, fmt.Errorf("marshal cache value for %q: %w", key, err)
		}
		_ = c.rdb.Set(loadCtx, key, encoded, ttl).Err()
		return loaded, nil
	})
	if err != nil {
		return zero, err
	}

	typed, ok := v.(T)
	if !ok {
		return zero, fmt.Errorf("unexpected singleflight type for key %q", key)
	}
	return typed, nil
}
