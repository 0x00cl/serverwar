// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"serverwar/internal/domain"
	"serverwar/internal/service"
)

// AuthMiddleware validates API key authentication.
func AuthMiddleware(playerService *service.PlayerService, apiKeySecret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		path := c.Path()
		for _, publicPath := range publicPaths {
			if path == publicPath || path == publicPath+"/" {
				return c.Next()
			}
		}

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return domain.ErrUnauthorized
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return domain.ErrUnauthorized
		}

		apiKey := parts[1]
		if apiKey == "" {
			return domain.ErrUnauthorized
		}

		// Use HMAC-SHA256 with secret key
		mac := hmac.New(sha256.New, []byte(apiKeySecret))
		mac.Write([]byte(apiKey))
		apiKeyHash := hex.EncodeToString(mac.Sum(nil))

		player, err := playerService.GetPlayerByAPIKey(c.Context(), apiKeyHash)
		if err != nil {
			if errors.Is(err, domain.ErrPlayerNotFound) {
				return domain.ErrUnauthorized
			}

			return domain.ErrInternalError
		}

		if !player.IsActive {
			return domain.ErrPlayerInactive
		}

		// Store player in context
		c.Locals("player", player)
		c.Locals("player_id", player.ID)

		return c.Next()
	}
}

func GetPlayer(c fiber.Ctx) *domain.Player {
	player, ok := c.Locals("player").(*domain.Player)
	if !ok {
		return nil
	}

	return player
}

func GetPlayerID(c fiber.Ctx) (any, bool) {
	id := c.Locals("player_id")

	return id, id != nil
}
