// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package middleware

import (
	redisstore "github.com/gofiber/storage/redis/v3"
)

// NewRateLimitStore creates a new Redis store for rate limiting
// If url is empty, it uses default localhost:6379.
func NewRateLimitStore(url string) *redisstore.Storage {
	if url == "" {
		return redisstore.New()
	}

	return redisstore.New(redisstore.Config{
		URL: url,
	})
}
