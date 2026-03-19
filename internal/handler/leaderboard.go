// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"serverwar/internal/handler/middleware"
	"serverwar/internal/service"
)

// LeaderboardHandler handles leaderboard-related HTTP requests.
type LeaderboardHandler struct {
	leaderboardService *service.LeaderboardService
}

func NewLeaderboardHandler(leaderboardService *service.LeaderboardService) *LeaderboardHandler {
	return &LeaderboardHandler{
		leaderboardService: leaderboardService,
	}
}

func (h *LeaderboardHandler) RegisterRoutes(app *fiber.App, playerService *service.PlayerService, apiKeySecret string) {
	api := app.Group("/v1")

	// Public leaderboard endpoint (accessible by browsers)
	api.Get("/game/leaderboard", h.GetLeaderboard)

	// Protected ranking endpoints (require authentication)
	protected := api.Group("", middleware.AuthMiddleware(playerService, apiKeySecret))
	protected.Get("/players/me/ranking", h.GetMyRanking)
}

// GetLeaderboard returns the top players
// @Summary Get leaderboard
// @Description Get the global leaderboard showing top players by server count. This is a public endpoint.
// @Tags leaderboard
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page (max 100)" default(50)
// @Success 200 {object} service.LeaderboardResult "Leaderboard entries"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/game/leaderboard [get].
func (h *LeaderboardHandler) GetLeaderboard(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "50"))

	result, err := h.leaderboardService.GetLeaderboard(c.Context(), page, perPage)
	if err != nil {
		return err
	}

	return c.JSON(result)
}

// GetMyRanking returns the current player's ranking
// @Summary Get my ranking
// @Description Get the authenticated player's current ranking and server count
// @Tags leaderboard
// @Produce json
// @Security BearerAuth
// @Param X-API-Client header string true "Any string value"
// @Success 200 {object} service.PlayerRanking "Player ranking"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/players/me/ranking [get].
func (h *LeaderboardHandler) GetMyRanking(c fiber.Ctx) error {
	playerID, err := getPlayerID(c)
	if err != nil {
		return err
	}

	ranking, err := h.leaderboardService.GetPlayerRanking(c.Context(), playerID)
	if err != nil {
		return err
	}

	return c.JSON(ranking)
}
