package utils

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var (
	usernamePattern = regexp.MustCompile(`^[a-z0-9_-]{3,32}$`)
	validate        = newValidator()
)

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	// Use json tag names in validation error maps instead of Go struct field names.
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			return fld.Name
		}
		return name
	})

	_ = v.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		return usernamePattern.MatchString(strings.ToLower(strings.TrimSpace(fl.Field().String())))
	})

	return v
}

// ValidateStruct validates any struct using go-playground/validator tags and returns
// a map of json_field -> human-readable error message, or nil if valid.
func ValidateStruct(s any) map[string]string {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var valErrs validator.ValidationErrors
	if !errors.As(err, &valErrs) {
		return map[string]string{"_error": err.Error()}
	}

	out := make(map[string]string, len(valErrs))
	for _, fe := range valErrs {
		out[fe.Field()] = formatValidationError(fe)
	}
	return out
}

// ParseAndValidate parses the JSON request body into T and validates its struct tags.
// On failure, it writes a standardized 400 APIResponse and returns false.
func ParseAndValidate[T any](c *fiber.Ctx) (*T, bool) {
	var body T
	if err := c.BodyParser(&body); err != nil {
		_ = FailMessage(c, fiber.StatusBadRequest, "INVALID_JSON", "invalid request body")
		return nil, false
	}

	if errs := ValidateStruct(&body); errs != nil {
		_ = FailMessage(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "validation failed", errs)
		return nil, false
	}

	return &body, true
}

func formatValidationError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s characters", fe.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", fe.Param())
	case "url":
		return "must be a valid URL"
	case "username":
		return "must be 3-32 lowercase letters, numbers, _ or -"
	default:
		return fmt.Sprintf("failed %s validation", fe.Tag())
	}
}
