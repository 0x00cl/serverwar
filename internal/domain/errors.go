// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import (
	"net/http"
	"serverwar/internal/gameerrors"
)

var (
	// Player errors.
	ErrPlayerNotFound = gameerrors.New(
		"player_not_found",
		"Player not found",
		http.StatusNotFound,
	)
	ErrPlayerInactive = gameerrors.New(
		"player_inactive",
		"Player is inactive",
		http.StatusForbidden,
	)
	ErrUsernameTaken = gameerrors.New(
		"username_taken",
		"Username already taken",
		http.StatusConflict,
	)
	ErrInvalidUsername = gameerrors.New(
		"invalid_username",
		"Invalid username",
		http.StatusBadRequest,
	)
	ErrUsernameDisallowed = gameerrors.New(
		"username_disallowed",
		"Username is not allowed",
		http.StatusBadRequest,
	)
	ErrInvalidAPIKey = gameerrors.New(
		"invalid_api_key",
		"Invalid API key",
		http.StatusUnauthorized,
	)
	ErrPlayerProtected = gameerrors.New(
		"player_protected",
		"Player is under protection",
		http.StatusForbidden,
	)
	ErrPlayerValidation = gameerrors.New(
		"validation_error",
		"Invalid request parameters",
		http.StatusBadRequest,
	)
	ErrTargetProtected = gameerrors.New(
		"target_protected",
		"Target player is under protection",
		http.StatusForbidden,
	)
	ErrRegistrationLimited = gameerrors.New(
		"registration_limited",
		"Registration limit exceeded for this IP",
		http.StatusTooManyRequests,
	)

	// Server errors.
	ErrServerNotFound = gameerrors.New(
		"server_not_found",
		"Server not found",
		http.StatusNotFound,
	)
	ErrServerOwned = gameerrors.New(
		"server_owned",
		"Server already owned by you",
		http.StatusConflict,
	)
	ErrServerOnCooldown = gameerrors.New(
		"server_on_cooldown",
		"Server is on cooldown",
		http.StatusConflict,
	)
	ErrCannotAttackSelf = gameerrors.New(
		"cannot_attack_self",
		"Cannot attack your own server",
		http.StatusBadRequest,
	)
	ErrServerNotOwned = gameerrors.New(
		"server_not_owned",
		"Server is not owned by you",
		http.StatusBadRequest,
	)
	ErrServerMissingIP = gameerrors.New(
		"missing_ip",
		"IP address is required",
		http.StatusBadRequest,
	)

	// Game errors.
	ErrAttackFailed = gameerrors.New(
		"attack_failed",
		"Attack failed - defense too strong",
		http.StatusBadRequest,
	)
	ErrNoUnownedServers = gameerrors.New(
		"no_unowned_servers",
		"No unowned servers available",
		http.StatusNotFound,
	)
	ErrInsufficientServers = gameerrors.New(
		"insufficient_servers",
		"Not enough servers available",
		http.StatusBadRequest,
	)

	// General errors.
	ErrInvalidIP = gameerrors.New(
		"invalid_ip",
		"Invalid IP address format",
		http.StatusBadRequest,
	)
	ErrRateLimitExceeded = gameerrors.New(
		"rate_limit_exceeded",
		"Rate limit exceeded",
		http.StatusTooManyRequests,
	)
	ErrInternalError = gameerrors.New(
		"internal_error",
		"Internal server error",
		http.StatusInternalServerError,
	)
	ErrUnauthorized = gameerrors.New(
		"unauthorized",
		"Unauthorized",
		http.StatusUnauthorized,
	)
)
