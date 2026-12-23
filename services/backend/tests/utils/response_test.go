package utils_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/vivek6201/biolynq/internal/utils"
)

func TestResponseEnvelope(t *testing.T) {
	app := fiber.New()
	app.Use(requestid.New())

	app.Get("/ok", func(c *fiber.Ctx) error {
		return utils.OK(c, map[string]string{"hello": "world"})
	})
	app.Get("/err", func(c *fiber.Ctx) error {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_INPUT", "bad request")
	})

	t.Run("success response", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/ok", nil))
		if err != nil {
			t.Fatalf("app.Test(/ok): %v", err)
		}
		defer func() { _ = resp.Body.Close() }()

		var body utils.APIResponse[map[string]string]
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !body.Success || body.Data["hello"] != "world" || body.Error != nil || body.ResponseID == "" {
			t.Fatalf("unexpected success body: %+v", body)
		}
	})

	t.Run("error response", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/err", nil))
		if err != nil {
			t.Fatalf("app.Test(/err): %v", err)
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
		}

		var body utils.APIResponse[any]
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Success || body.Data != nil || body.Error == nil || body.ResponseID == "" {
			t.Fatalf("unexpected error body: %+v", body)
		}
	})
}
