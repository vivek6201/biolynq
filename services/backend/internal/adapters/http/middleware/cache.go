package middleware

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
)

type cachedHTTPResponse struct {
	Status      int    `json:"status"`
	ContentType string `json:"content_type"`
	Body        []byte `json:"body"`
}

// ResponseCacheConfig configures endpoint-level HTTP response caching.
type ResponseCacheConfig struct {
	TTL        time.Duration
	KeyPrefix  string
	KeyBuilder func(c *fiber.Ctx) string
}

// ResponseCache caches successful GET/HEAD endpoint responses in Redis.
// It fails open on Redis errors so endpoints remain available if Redis hiccups.
func ResponseCache(store *cache.Cache, cfg ResponseCacheConfig) fiber.Handler {
	if cfg.TTL <= 0 {
		cfg.TTL = 60 * time.Second
	}
	if cfg.KeyPrefix == "" {
		cfg.KeyPrefix = "bl:v1:http:"
	}

	var keys cache.Keys

	return func(c *fiber.Ctx) error {
		if store == nil {
			return c.Next()
		}
		method := c.Method()
		if method != http.MethodGet && method != http.MethodHead {
			return c.Next()
		}
		// Never cache authenticated requests to prevent cross-user data leaks.
		if c.Get(fiber.HeaderAuthorization) != "" ||
			c.Cookies(UserSessionCookie) != "" ||
			c.Cookies(AdminSessionCookie) != "" {
			return c.Next()
		}

		var key string
		if cfg.KeyBuilder != nil {
			key = keys.Build(cfg.KeyPrefix, cfg.KeyBuilder(c))
		} else {
			key = keys.Hash("http", method, c.OriginalURL())
		}

		if raw, err := store.Get(c.UserContext(), key); err == nil {
			var entry cachedHTTPResponse
			if err := json.Unmarshal(raw, &entry); err == nil {
				c.Set(fiber.HeaderContentType, entry.ContentType)
				c.Set("X-Cache", "HIT")
				return c.Status(entry.Status).Send(entry.Body)
			}
		}

		c.Set("X-Cache", "MISS")
		if err := c.Next(); err != nil {
			return err
		}

		status := c.Response().StatusCode()
		if status >= http.StatusOK && status < http.StatusMultipleChoices {
			body := append([]byte(nil), c.Response().Body()...)
			entry := cachedHTTPResponse{
				Status:      status,
				ContentType: string(c.Response().Header.ContentType()),
				Body:        body,
			}
			if encoded, err := json.Marshal(entry); err == nil {
				if err := store.Set(c.UserContext(), key, encoded, cfg.TTL); err != nil {
					slog.Warn("failed to write response cache", "key", key, "error", err)
				}
			}
		}

		return nil
	}
}
