package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/utils"
)

const DeviceCookieName = "biolynq_did"

// dualSlidingWindowLua checks both device and IP sliding windows in a single Redis round-trip.
var slidingWindowLua = goredis.NewScript(`
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local dev_limit = tonumber(ARGV[3])
local ip_limit = tonumber(ARGV[4])
local member = ARGV[5]

local limits = {dev_limit, ip_limit}
local counts = {}

for i = 1, 2 do
	local key = KEYS[i]
	redis.call("ZREMRANGEBYSCORE", key, 0, now - window)
	local count = redis.call("ZCARD", key)
	if count >= limits[i] then
		local oldest = redis.call("ZRANGE", key, 0, 0, "WITHSCORES")
		local retry_ms = window
		if #oldest >= 2 then
			retry_ms = math.max(1, (tonumber(oldest[2]) + window) - now)
		end
		return {0, 0, retry_ms}
	end
	counts[i] = count
end

local min_remaining = dev_limit
for i = 1, 2 do
	local key = KEYS[i]
	redis.call("ZADD", key, now, member)
	redis.call("PEXPIRE", key, window)
	local rem = limits[i] - counts[i] - 1
	if rem < min_remaining then
		min_remaining = rem
	end
end

return {1, min_remaining, 0}
`)

// RateLimitPolicy defines dual IP + Device rate limits for a route group.
type RateLimitPolicy struct {
	Group         string
	Window        time.Duration
	DeviceLimit   int
	IPLimit       int
	FailClosed    bool
	SigningSecret string
}

// RateLimit enforces both per-device and per-IP sliding-window limits using Redis.
// Only HMAC-signed biolynq_did cookies are trusted as device IDs; forged or missing
// cookies fall back to an IP + User-Agent hash and receive a signed cookie.
func RateLimit(store *cache.Client, p RateLimitPolicy) fiber.Handler {
	var keys cache.Keys

	return func(c *fiber.Ctx) error {
		if store == nil || store.Raw == nil {
			return c.Next()
		}

		ip := normalizeIP(c.IP())
		devID := extractVerifiedDeviceKey(c, keys, ip, p.SigningSecret)

		ipKey := keys.Build("rl", strings.ToLower(p.Group), "ip", ip)
		devKey := keys.Build("rl", strings.ToLower(p.Group), "dev", devID)

		nowMs := time.Now().UnixMilli()
		winMs := p.Window.Milliseconds()
		reqID := utils.ResponseID(c)

		res, err := slidingWindowLua.Run(
			c.UserContext(),
			store.Raw,
			[]string{devKey, ipKey},
			nowMs,
			winMs,
			p.DeviceLimit,
			p.IPLimit,
			fmt.Sprintf("%d-%s", nowMs, reqID),
		).Int64Slice()
		if err != nil {
			if p.FailClosed {
				return utils.FailMessage(c, fiber.StatusServiceUnavailable, "RATE_LIMITER_UNAVAILABLE", "service temporarily unavailable")
			}
			return c.Next()
		}

		allowed, minRemaining, retryAfterMs := res[0] == 1, int(res[1]), res[2]
		if !allowed {
			retrySec := int(math.Ceil(float64(retryAfterMs) / 1000.0))
			c.Set("Retry-After", strconv.Itoa(retrySec))
			c.Set("X-RateLimit-Remaining", "0")
			return utils.FailMessage(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "too many requests", fiber.Map{
				"retry_after": retrySec,
			})
		}

		c.Set("X-RateLimit-Limit", strconv.Itoa(p.DeviceLimit))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(minRemaining))
		return c.Next()
	}
}

func extractVerifiedDeviceKey(c *fiber.Ctx, keys cache.Keys, ip, secret string) string {
	if secret != "" {
		if raw := strings.TrimSpace(c.Cookies(DeviceCookieName)); raw != "" {
			if id, ok := verifySignedDeviceID(raw, secret); ok {
				return id
			}
		}

		// Issue a signed HttpOnly device cookie for subsequent browser requests,
		// while using IP+UA hash for this unverified request so rotating cookies doesn't bypass limits.
		newID := uuid.NewString()
		c.Cookie(&fiber.Cookie{
			Name:     DeviceCookieName,
			Value:    signDeviceID(newID, secret),
			Path:     "/",
			Expires:  time.Now().Add(365 * 24 * time.Hour),
			HTTPOnly: true,
			Secure:   c.Protocol() == "https",
			SameSite: "Lax",
		})
	}

	return keys.Hash("ua", ip, c.Get(fiber.HeaderUserAgent), c.Get(fiber.HeaderAcceptLanguage))
}

func signDeviceID(id, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(id))
	sig := hex.EncodeToString(mac.Sum(nil))
	return id + "." + sig
}

func verifySignedDeviceID(cookieVal, secret string) (string, bool) {
	parts := strings.SplitN(cookieVal, ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", false
	}
	expected := signDeviceID(parts[0], secret)
	if hmac.Equal([]byte(cookieVal), []byte(expected)) {
		return parts[0], true
	}
	return "", false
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
