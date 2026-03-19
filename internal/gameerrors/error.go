// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package gameerrors

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

func HttpErrorHandler(c fiber.Ctx, err error) error {
	code := "internal_server_error"
	message := "Internal server error"
	statusCode := 500

	var e *fiber.Error
	if errors.As(err, &e) {
		statusCode = e.Code
		message = e.Message
		code = "error"
	}

	var egame *GameError
	if errors.As(err, &egame) {
		code = egame.Code
		message = egame.Message
		statusCode = egame.StatusCode
	}

	var validateErrs validator.ValidationErrors
	if errors.As(err, &validateErrs) {
		fields := make([]fiber.Map, 0, len(validateErrs))
		for _, e := range validateErrs {
			fields = append(fields, fiber.Map{
				"field":   e.Field(),
				"message": validationMessage(e),
			})
		}

		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "validation_error",
			"message": "An error was found in the submitted fields.",
			"fields":  fields,
		})
	}

	// Log unexpected errors
	if statusCode == fiber.StatusInternalServerError {
		log.Error("Internal error: ", err)
	}

	return c.Status(statusCode).JSON(fiber.Map{
		"error":   code,
		"message": message,
	})
}

// GameError represents a domain error with additional context.
type GameError struct {
	Code       string // API error identifier
	Message    string // Safe message for client
	StatusCode int    // HTTP Status code
	Err        error  // Internal error
}

func (e *GameError) Error() string {
	return e.Message
}

func (e *GameError) Unwrap() error {
	return e.Err
}

func New(code, message string, status int) *GameError {
	return &GameError{
		Code:       code,
		Message:    message,
		StatusCode: status,
	}
}

func Wrap(err error, code, message string, status int) *GameError {
	return &GameError{
		Code:       code,
		Message:    message,
		StatusCode: status,
		Err:        err,
	}
}

func Internal(err error) *GameError {
	return Wrap(err, "internal_error", "Internal server error", fiber.StatusInternalServerError)
}

func validationMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "this field is required"

	case "min":
		return fmt.Sprintf("must be at least %s characters", e.Param())

	case "max":
		return fmt.Sprintf("must be at most %s characters", e.Param())

	case "alphanum":
		return "must contain only alphanumeric characters"

	case "ipv4":
		return "must be a valid IPv4 address"

	default:
		return "invalid value"
	}
}
