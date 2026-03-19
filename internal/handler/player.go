// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"serverwar/internal/domain"
	"serverwar/internal/handler/middleware"
	"serverwar/internal/service"
)

// PlayerHandler handles player-related HTTP requests.
type PlayerHandler struct {
	playerService *service.PlayerService
}

func NewPlayerHandler(playerService *service.PlayerService) *PlayerHandler {
	return &PlayerHandler{
		playerService: playerService,
	}
}

func (h *PlayerHandler) RegisterRoutes(app *fiber.App, apiKeySecret string) {
	api := app.Group("/v1")

	// Public routes
	api.Post("/players/register", h.Register)

	// Protected routes
	players := api.Group("/players", middleware.AuthMiddleware(h.playerService, apiKeySecret))
	players.Get("/me", h.GetCurrentPlayer)
	players.Delete("/me", h.DeactivateAccount)
}

// Register handles player registration
// @Summary Register a new player
// @Description Register a new player account and receive an API key for authentication. New players receive initial servers and protection period.
// @Tags players
// @Accept json
// @Produce json
// @Param request body service.RegisterPlayerRequest true "Player registration details"
// @Param X-API-Client header string true "Any string value"
// @Success 201 {object} service.RegisterPlayerResponse "Player registered successfully"
// @Failure 400 {object} ValidationErrorResponse "Invalid request body"
// @Failure 409 {object} ConflictErrorResponse "Username already taken"
// @Failure 429 {object} RateLimitErrorResponse "Too many registrations from this IP"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/players/register [post].
func (h *PlayerHandler) Register(c fiber.Ctx) error {
	var req service.RegisterPlayerRequest
	if err := c.Bind().JSON(&req); err != nil {
		return err
	}

	clientIP := c.IP()

	result, err := h.playerService.Register(c.Context(), service.RegisterPlayerRequest{
		Username: req.Username,
	}, clientIP)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}

// PlayerInfo represents the current player information.
type PlayerInfo struct {
	// Unique player identifier
	ID string `example:"550e8400-e29b-41d4-a716-446655440000" json:"id"`
	// Player's username
	Username string `example:"hacker123" json:"username"`
	// Account creation timestamp
	CreatedAt string `example:"2024-01-15T10:30:00Z" json:"created_at"`
	// Last activity timestamp
	LastActive string `example:"2024-01-15T12:45:00Z" json:"last_active"`
	// Number of servers owned
	ServerCount int64 `example:"5" json:"server_count"`
	// Protection status information
	Protection ProtectionInfo `json:"protection"`
}

// ProtectionInfo represents player protection status.
type ProtectionInfo struct {
	// Whether the player is currently protected
	IsProtected bool `example:"true" json:"is_protected"`
	// Protection end time (if protected)
	ProtectionUntil string `example:"2024-01-22T10:30:00Z" json:"protection_until,omitempty"`
	// Remaining protection time (if protected)
	Remaining string `example:"120h0m0s" json:"remaining,omitempty"`
}

// GetCurrentPlayer returns the current authenticated player
// @Summary Get current player info
// @Description Get information about the currently authenticated player, including server count and protection status
// @Tags players
// @Produce json
// @Security BearerAuth
// @Param X-API-Client header string true "Any string value"
// @Success 200 {object} PlayerInfo "Player information"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/players/me [get].
func (h *PlayerHandler) GetCurrentPlayer(c fiber.Ctx) error {
	player := middleware.GetPlayer(c)
	if player == nil {
		return domain.ErrUnauthorized
	}

	freshPlayer, err := h.playerService.GetPlayer(c.Context(), player.ID)
	if err != nil {
		return err
	}

	stats, err := h.playerService.GetPlayerStats(c.Context(), player.ID)
	if err != nil {
		return err
	}

	response := &PlayerInfo{
		ID:          freshPlayer.ID.String(),
		Username:    freshPlayer.Username,
		CreatedAt:   freshPlayer.CreatedAt.Format(time.RFC3339),
		LastActive:  freshPlayer.LastActiveAt.Format(time.RFC3339),
		ServerCount: stats.ServerCount,
	}

	// Add protection info
	if freshPlayer.IsProtected() {
		response.Protection = ProtectionInfo{
			IsProtected:     true,
			ProtectionUntil: freshPlayer.ProtectionUntil.Format(time.RFC3339),
			Remaining:       freshPlayer.ProtectionRemaining().String(),
		}
	} else {
		response.Protection = ProtectionInfo{
			IsProtected: false,
		}
	}

	return c.JSON(response)
}

// DeactivateAccount deactivates the current player's account
// @Summary Deactivate player account
// @Description Deactivate the current player's account. This action is irreversible.
// @Tags players
// @Produce json
// @Security BearerAuth
// @Param X-API-Client header string true "Any string value"
// @Success 200 {object} MessageResponse "Account deactivated successfully"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/players/me [delete].
func (h *PlayerHandler) DeactivateAccount(c fiber.Ctx) error {
	player := middleware.GetPlayer(c)

	err := h.playerService.DeactivatePlayer(c.Context(), player.ID)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Account deactivated successfully",
	})
}

// --- Helper functions.
func getPlayerID(c fiber.Ctx) (uuid.UUID, error) {
	id, ok := middleware.GetPlayerID(c)
	if !ok {
		return uuid.Nil, domain.ErrInvalidAPIKey
	}

	return id.(uuid.UUID), nil
}
