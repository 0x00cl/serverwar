// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package handler

// ErrorResponse represents a generic error response.
type ErrorResponse struct {
	// Error code
	Error string `example:"invalid_request" json:"error"`
	// Human-readable error message
	Message string `example:"Invalid request body" json:"message"`
	// Additional error details (optional)
	Details any `json:"details,omitempty"`
}

// ValidationErrorResponse represents validation error responses (400)
// @Description Error response for invalid request body or query parameters.
type ValidationErrorResponse struct {
	// Error code
	Error string `example:"validation_failed" json:"error"`
	// Human-readable error message
	Message string `example:"Request validation failed" json:"message"`
	// List of validation errors
	Errors []ValidationErrorItem `json:"errors"`
}

// ValidationErrorItem represents a single validation error.
type ValidationErrorItem struct {
	// Field that failed validation
	Field string `example:"username" json:"field"`
	// Error message for this field
	Message string `example:"Value is too short (minimum: 3)" json:"message"`
}

// AuthenticationErrorResponse represents authentication error responses (401)
// @Description Error response when authentication fails or is missing.
type AuthenticationErrorResponse struct {
	// Error code
	Error string `example:"invalid_api_key" json:"error"`
	// Human-readable error message
	Message string `example:"Invalid or missing API key" json:"message"`
}

// ForbiddenErrorResponse represents forbidden error responses (403)
// @Description Error response when access is denied due to protection rules or ownership.
type ForbiddenErrorResponse struct {
	// Error code
	Error string `example:"player_protected" json:"error"`
	// Human-readable error message
	Message string `example:"Target player is under protection" json:"message"`
}

// NotFoundErrorResponse represents not found error responses (404)
// @Description Error response when a requested resource is not found.
type NotFoundErrorResponse struct {
	// Error code
	Error string `example:"not_found" json:"error"`
	// Human-readable error message
	Message string `example:"Server not found" json:"message"`
}

// ConflictErrorResponse represents conflict error responses (409)
// @Description Error response when there's a conflict with current state (e.g., username taken, server owned).
type ConflictErrorResponse struct {
	// Error code
	Error string `example:"username_taken" json:"error"`
	// Human-readable error message
	Message string `example:"Username is already taken" json:"message"`
}

// RateLimitErrorResponse represents rate limit error responses (429)
// @Description Error response when rate limit is exceeded.
type RateLimitErrorResponse struct {
	// Error code
	Error string `example:"rate_limit_exceeded" json:"error"`
	// Human-readable error message
	Message string `example:"Rate limit exceeded. Please try again later." json:"message"`
	// Seconds until retry
	RetryAfter int `example:"60" json:"retry_after_seconds"`
}

// InternalErrorResponse represents internal server error responses (500)
// @Description Error response for unexpected internal errors.
type InternalErrorResponse struct {
	// Error code
	Error string `example:"internal_error" json:"error"`
	// Human-readable error message
	Message string `example:"An unexpected error occurred" json:"message"`
}

// MessageResponse represents a simple message response.
type MessageResponse struct {
	// Response message
	Message string `example:"Operation completed successfully" json:"message"`
}
