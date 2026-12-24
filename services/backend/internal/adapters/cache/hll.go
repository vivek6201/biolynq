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
// Uses an atomic Lua script so PFADD and EXPIRE NX cannot split across a crash.
var pfAddExpireScript = goredis.NewScript(`
local added = redis.call("PFADD", KEYS[1], ARGV[1])
if tonumber(ARGV[2]) > 0 then
	redis.call("EXPIRE", KEYS[1], ARGV[2], "NX")
end
return added
`)

func (v *VisitorTracker) IsNewVisitor(ctx context.Context, key, member string, ttl time.Duration) (bool, error) {
	if v == nil || v.rdb == nil || member == "" {
		return false, nil
	}

	ttlSec := int64(ttl / time.Second)
	added, err := pfAddExpireScript.Run(ctx, v.rdb, []string{key}, member, ttlSec).Int64()
	if err != nil {
		return false, err
	}
	return added == 1, nil
}
