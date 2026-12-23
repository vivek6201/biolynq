package utils

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// APIResponse is the standard envelope returned by all HTTP API endpoints.
type APIResponse[T any] struct {
	Success    bool   `json:"success"`
	Data       T      `json:"data,omitempty"`
	Error      any    `json:"error,omitempty"`
	ResponseID string `json:"response_id"`
}

// ErrorDetail provides a structured error payload for APIResponse.Error.
type ErrorDetail struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// ResponseID extracts the request ID set by Fiber's requestid middleware,
// falling back to a fresh UUIDv4 if none is present.
func ResponseID(c *fiber.Ctx) string {
	if c != nil {
		if id, ok := c.Locals("requestid").(string); ok && id != "" {
			return id
		}
		if id := c.Get(fiber.HeaderXRequestID); id != "" {
			return id
		}
	}
	return uuid.NewString()
}

// JSON sends a successful APIResponse with the given HTTP status code.
func JSON[T any](c *fiber.Ctx, status int, data T) error {
	return c.Status(status).JSON(APIResponse[T]{
		Success:    true,
		Data:       data,
		ResponseID: ResponseID(c),
	})
}

// OK sends a 200 OK APIResponse.
func OK[T any](c *fiber.Ctx, data T) error {
	return JSON(c, fiber.StatusOK, data)
}

// Created sends a 201 Created APIResponse.
func Created[T any](c *fiber.Ctx, data T) error {
	return JSON(c, fiber.StatusCreated, data)
}

// Fail sends an error APIResponse with an arbitrary error payload.
func Fail(c *fiber.Ctx, status int, errPayload any) error {
	if err, ok := errPayload.(error); ok {
		errPayload = ErrorDetail{Message: err.Error()}
	}
	return c.Status(status).JSON(APIResponse[any]{
		Success:    false,
		Error:      errPayload,
		ResponseID: ResponseID(c),
	})
}

// FailMessage sends an error APIResponse with a structured ErrorDetail.
func FailMessage(c *fiber.Ctx, status int, code, message string, details ...any) error {
	detail := ErrorDetail{
		Code:    code,
		Message: message,
	}
	if len(details) == 1 {
		detail.Details = details[0]
	} else if len(details) > 1 {
		detail.Details = fmt.Sprint(details...)
	}
	return Fail(c, status, detail)
}
