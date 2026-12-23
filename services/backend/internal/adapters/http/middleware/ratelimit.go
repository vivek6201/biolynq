package middleware

import (
	"fmt"
	"math"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	goredis "github.com/redis/go-redis/v9"

	redisadapter "github.com/vivek6201/biolynq/internal/adapters/redis"
	"github.com/vivek6201/biolynq/internal/utils"
)

const DeviceCookieName = "biolynq_did"

var slidingWindowLua = goredis.NewScript(`
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]

redis.call("ZREMRANGEBYSCORE", key, 0, now - window)
local count = redis.call("ZCARD", key)

if count >= limit then
	local oldest = redis.call("ZRANGE", key, 0, 0, "WITHSCORES")
	local retry_ms = window
	if #oldest >= 2 then
		retry_ms = math.max(1, (tonumber(oldest[2]) + window) - now)
	end
	return {0, 0, retry_ms}
end

redis.call("ZADD", key, now, member)
redis.call("PEXPIRE", key, window)
return {1, limit - count - 1, 0}
`)

// RateLimitPolicy defines dual IP + Device rate limits for a route group.
type RateLimitPolicy struct {
	Group       string
	Window      time.Duration
	DeviceLimit int
	IPLimit     int
	FailClosed  bool
}

// RateLimit enforces both per-device and per-IP sliding-window limits using Redis.
func RateLimit(rdb *redisadapter.Client, p RateLimitPolicy) fiber.Handler {
	var keys redisadapter.Keys

	return func(c *fiber.Ctx) error {
		if rdb == nil || rdb.Raw == nil {
			return c.Next()
		}

		ipKey := keys.Build("rl", strings.ToLower(p.Group), "ip", normalizeIP(c.IP()))
		devKey := keys.Build("rl", strings.ToLower(p.Group), "dev", extractDeviceKey(c, keys))

		nowMs := time.Now().UnixMilli()
		winMs := p.Window.Milliseconds()
		reqID := utils.ResponseID(c)

		checks := []struct {
			key   string
			limit int
		}{
			{devKey, p.DeviceLimit},
			{ipKey, p.IPLimit},
		}

		minRemaining := p.DeviceLimit
		for _, chk := range checks {
			res, err := slidingWindowLua.Run(
				c.UserContext(),
				rdb.Raw,
				[]string{chk.key},
				nowMs,
				winMs,
				chk.limit,
				fmt.Sprintf("%d-%s", nowMs, reqID),
			).Int64Slice()
			if err != nil {
				if p.FailClosed {
					return utils.FailMessage(c, fiber.StatusServiceUnavailable, "RATE_LIMITER_UNAVAILABLE", "service temporarily unavailable")
				}
				return c.Next()
			}

			allowed, remaining, retryAfterMs := res[0] == 1, int(res[1]), res[2]
			if !allowed {
				retrySec := int(math.Ceil(float64(retryAfterMs) / 1000.0))
				c.Set("Retry-After", strconv.Itoa(retrySec))
				c.Set("X-RateLimit-Remaining", "0")
				return utils.FailMessage(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "too many requests", fiber.Map{
					"retry_after": retrySec,
				})
			}
			if remaining < minRemaining {
				minRemaining = remaining
			}
		}

		c.Set("X-RateLimit-Limit", strconv.Itoa(p.DeviceLimit))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(minRemaining))
		return c.Next()
	}
}

func extractDeviceKey(c *fiber.Ctx, keys redisadapter.Keys) string {
	if did := strings.TrimSpace(c.Cookies(DeviceCookieName)); did != "" {
		return did
	}
	if did := strings.TrimSpace(c.Get("X-Device-ID")); did != "" {
		return did
	}
	return keys.Hash("ua", c.Get(fiber.HeaderUserAgent), c.Get(fiber.HeaderAcceptLanguage))
}

func normalizeIP(raw string) string {
	ip := net.ParseIP(strings.TrimSpace(raw))
	if ip == nil {
		return "unknown"
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	mask := net.CIDRMask(64, 128)
	return ip.Mask(mask).String()
}
