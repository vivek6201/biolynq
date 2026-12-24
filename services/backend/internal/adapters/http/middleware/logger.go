package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/utils"
)

// RequestLogger logs structured JSON access logs via slog to stdout.
func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Path() == "/healthz" || c.Path() == "/readyz" {
			return c.Next()
		}

		start := time.Now()
		err := c.Next()
		latency := time.Since(start)

		status := c.Response().StatusCode()
		attrs := []any{
			"request_id", utils.ResponseID(c),
			"method", c.Method(),
			"path", c.Path(),
			"status", status,
			"latency_ms", float64(latency.Microseconds()) / 1000.0,
			"ip", c.IP(),
			"user_agent", c.Get(fiber.HeaderUserAgent),
		}
		if err != nil {
			attrs = append(attrs, "error", err.Error())
		}

		switch {
		case status >= 500:
			slog.Error("http request", attrs...)
		case status >= 400:
			slog.Warn("http request", attrs...)
		default:
			slog.Info("http request", attrs...)
		}

		return err
	}
}
