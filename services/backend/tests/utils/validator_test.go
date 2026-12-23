package utils_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/vivek6201/biolynq/internal/utils"
)

type samplePayload struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Username string `json:"username" validate:"required,username"`
}

func TestParseAndValidate(t *testing.T) {
	app := fiber.New()
	app.Post("/test", func(c *fiber.Ctx) error {
		body, ok := utils.ParseAndValidate[samplePayload](c)
		if !ok {
			return nil
		}
		return utils.OK(c, body)
	})

	badBody, _ := json.Marshal(map[string]string{
		"email":    "not-an-email",
		"password": "123",
		"username": "ab",
	})
	req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(badBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}

	var env utils.APIResponse[any]
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if env.Success {
		t.Fatalf("expected success=false, got true")
	}
}
