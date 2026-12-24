package cache

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// VisitorTracker estimates unique visitors per key using Redis HyperLogLog (PFADD).
type VisitorTracker struct {
	rdb *goredis.Client
}

// NewVisitorTracker constructs a VisitorTracker backed by the cache Client.
func NewVisitorTracker(client *Client) *VisitorTracker {
	if client == nil {
		return nil
	}
	return &VisitorTracker{rdb: client.Raw}
}

// IsNewVisitor returns true if member was not previously observed in key's HyperLogLog.
// On a new key, it sets the provided TTL so old daily keys expire automatically.
func (v *VisitorTracker) IsNewVisitor(ctx context.Context, key, member string, ttl time.Duration) (bool, error) {
	if v == nil || v.rdb == nil || member == "" {
		return false, nil
	}

	added, err := v.rdb.PFAdd(ctx, key, member).Result()
	if err != nil {
		return false, err
	}
	if added == 1 && ttl > 0 {
		_ = v.rdb.Expire(ctx, key, ttl).Err()
	}
	return added == 1, nil
}
