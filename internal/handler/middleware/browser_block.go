// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
)

var browserUserAgents = []string{
	"mozilla",
	"chrome",
	"safari",
	"firefox",
	"edge",
	"opera",
	"webkit",
	"gecko",
	"trident",
	"blink",
}

// publicPaths is a list of paths that should be accessible without browser blocking.
var publicPaths = []string{
	"/v1/health",
	"/v1/game/leaderboard",
	"/v1/",
}

// BrowserBlockMiddleware creates middleware that blocks browser-based requests
// It checks for:
// 1. Browser User-Agent
// 2. Origin/Referer header presence (only for non-public paths)
// 3. Required X-API-Client header
// Public paths are exempted from browser blocking.
func BrowserBlockMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		path := c.Path()
		isPublicPath := false

		for _, publicPath := range publicPaths {
			if path == publicPath || path == publicPath+"/" {
				isPublicPath = true

				break
			}
		}

		if isPublicPath {
			return c.Next()
		}

		// Check 1: User-Agent contains browser signatures
		userAgent := strings.ToLower(c.Get("User-Agent"))
		if userAgent != "" {
			for _, browser := range browserUserAgents {
				if strings.Contains(userAgent, browser) {
					return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
						"error":   "browser_not_allowed",
						"message": "This API is not accessible via web browsers. Found User-Agent matches browser name.",
					})
				}
			}
		}

		// Check 2: Origin header presence (browsers send this for cross-origin requests)
		if origin := c.Get("Origin"); origin != "" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "browser_not_allowed",
				"message": "This API is not accessible via web browsers. Found Origin header presence.",
			})
		}

		// Check 3: Referer header presence (browsers send this)
		if referer := c.Get("Referer"); referer != "" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "browser_not_allowed",
				"message": "This API is not accessible via web browsers. Found Referer header presence.",
			})
		}

		// Check 4: Required custom header
		if apiClient := c.Get("X-API-Client"); apiClient == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "missing_api_client_header",
				"message": "X-API-Client header is required. Please use an API client.",
			})
		}

		return c.Next()
	}
}
