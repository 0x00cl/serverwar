// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"serverwar/internal/domain"
	"serverwar/internal/handler/middleware"
	"serverwar/internal/service"
)

// ServerHandler handles server-related HTTP requests.
type ServerHandler struct {
	serverService *service.ServerService
}

func NewServerHandler(serverService *service.ServerService) *ServerHandler {
	return &ServerHandler{
		serverService: serverService,
	}
}

func (h *ServerHandler) RegisterRoutes(app *fiber.App, playerService *service.PlayerService, apiKeySecret string) {
	api := app.Group("/v1/servers")

	// All server routes require authentication
	api.Use(middleware.AuthMiddleware(playerService, apiKeySecret))

	api.Get("/", h.GetServers)
	api.Get("/mine", h.GetMyServers)
	api.Get("/unowned", h.GetUnownedServers)
	api.Get("/:ip", h.GetServer)
}

// GetServers returns all servers with pagination
// @Summary Get all servers
// @Description Get a paginated list of all servers in the game
// @Tags servers
// @Produce json
// @Security BearerAuth
// @Param X-API-Client header string true "Any string value"
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page (max 100)" default(50)
// @Success 200 {object} service.ServerListResult "List of servers"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/servers [get].
func (h *ServerHandler) GetServers(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "50"))

	result, err := h.serverService.GetServers(c.Context(), page, perPage)
	if err != nil {
		return err
	}

	return c.JSON(result)
}

// GetServer returns a specific server by IP
// @Summary Get server by IP
// @Description Get detailed information about a specific server by its IP address
// @Tags servers
// @Produce json
// @Security BearerAuth
// @Param ip path string true "Server IP address"
// @Param X-API-Client header string true "Any string value"
// @Success 200 {object} service.ServerDetail "Server details"
// @Failure 400 {object} ValidationErrorResponse "Invalid IP address"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 404 {object} NotFoundErrorResponse "Server not found"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/servers/{ip} [get].
func (h *ServerHandler) GetServer(c fiber.Ctx) error {
	ip := c.Params("ip")
	if ip == "" {
		return domain.ErrServerMissingIP
	}

	result, err := h.serverService.GetServer(c.Context(), ip)
	if err != nil {
		return err
	}

	return c.JSON(result)
}

// GetMyServers returns all servers owned by the current player
// @Summary Get my servers
// @Description Get all servers owned by the authenticated player
// @Tags servers
// @Produce json
// @Security BearerAuth
// @Param X-API-Client header string true "Any string value"
// @Success 200 {object} service.MyServers "List of owned servers"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/servers/mine [get].
func (h *ServerHandler) GetMyServers(c fiber.Ctx) error {
	playerID, err := getPlayerID(c)
	if err != nil {
		return err
	}

	servers, err := h.serverService.GetPlayerServers(c.Context(), playerID)
	if err != nil {
		return err
	}

	return c.JSON(servers)
}

// GetUnownedServers returns unowned servers with pagination
// @Summary Get unowned servers
// @Description Get a paginated list of unowned servers that can be captured
// @Tags servers
// @Produce json
// @Security BearerAuth
// @Param X-API-Client header string true "Any string value"
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page (max 100)" default(50)
// @Success 200 {object} service.ServerListResult "List of unowned servers"
// @Failure 401 {object} AuthenticationErrorResponse "Not authenticated"
// @Failure 500 {object} InternalErrorResponse "Internal server error"
// @x-codeSamples file
// @Router /v1/servers/unowned [get].
func (h *ServerHandler) GetUnownedServers(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "50"))

	result, err := h.serverService.GetUnownedServers(c.Context(), page, perPage)
	if err != nil {
		return err
	}

	return c.JSON(result)
}
