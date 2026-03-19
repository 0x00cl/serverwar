// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"github.com/gofiber/fiber/v3"

	"serverwar/internal/handler/middleware"
	"serverwar/internal/service"
)

// GameHandler handles game action HTTP requests.
type GameHandler struct {
	gameService *service.GameService
}

func NewGameHandler(gameService *service.GameService) *GameHandler {
	return &GameHandler{
		gameService: gameService,
	}
}

func (h *GameHandler) RegisterRoutes(app *fiber.App, playerService *service.PlayerService, apiKeySecret string) {
	api := app.Group("/v1")

	// All game routes require authentication
	protected := api.Use(middleware.AuthMiddleware(playerService, apiKeySecret))

	protected.Post("/servers/:ip/attack", h.Attack)
	protected.Post("/servers/:ip/scout", h.Scout)
	protected.Get("/game/status", h.GetGameStatus)
}

// Attack handles an attack on a server
// @Summary Attack a server
// @Description Attack a target server using one of your servers. If your bandwidth exceeds the target's CPU/memory, you capture the server. Both servers go on cooldown after an attack.
// @Tags game
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param X-API-Client header string true "Any string value"
// @Param ip path string true "Target server IP address"
// @Param request body service.AttackRequest true "Attack details"
// @Success 200 {object} service.AttackResult "Attack result"
// @Failure 400 {object} ValidationErrorResponse "Invalid request"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 403 {object} ForbiddenErrorResponse "Cannot attack (protected player, own server, etc.)"
// @Failure 404 {object} NotFoundErrorResponse "Server not found"
// @Failure 409 {object} ConflictErrorResponse "Server on cooldown or attack failed"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/servers/{ip}/attack [post].
func (h *GameHandler) Attack(c fiber.Ctx) error {
	playerID, err := getPlayerID(c)
	if err != nil {
		return err
	}

	var req service.AttackRequest
	if err := c.Bind().JSON(&req); err != nil {
		return err
	}
	
	targetIP := c.Params("ip")

	result, err := h.gameService.Attack(c.Context(), playerID, targetIP, req)
	if err != nil {
		return err
	}

	return c.JSON(result)
}

// Scout handles scouting a server
// @Summary Scout a server
// @Description Gather intelligence on a target server. Reveals owner, defense strength, and cooldown status.
// @Tags game
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param X-API-Client header string true "Any string value"
// @Param ip path string true "Target server IP address"
// @Success 200 {object} service.ScoutResult "Scout result"
// @Failure 400 {object} ValidationErrorResponse "Invalid request"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 404 {object} NotFoundErrorResponse "Server not found"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/servers/{ip}/scout [post].
func (h *GameHandler) Scout(c fiber.Ctx) error {
	targetIP := c.Params("ip")

	result, err := h.gameService.Scout(c.Context(), targetIP)
	if err != nil {
		return err
	}

	return c.JSON(result)
}

// GetGameStatus returns the overall game status
// @Summary Get game status
// @Description Get overall game statistics including total servers, owned servers, and player count
// @Tags game
// @Produce json
// @Security BearerAuth
// @Param X-API-Client header string true "Any string value"
// @Success 200 {object} service.GameStatus "Game status"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/game/status [get].
func (h *GameHandler) GetGameStatus(c fiber.Ctx) error {
	status, err := h.gameService.GetGameStatus(c.Context())
	if err != nil {
		return err
	}

	return c.JSON(status)
}
