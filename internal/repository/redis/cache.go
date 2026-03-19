// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package redis

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/google/uuid"
)

const (
	// ServerOwnershipKey is the key for server ownership hash.
	ServerOwnershipKey = "server:ownership"
	// ServerCooldownKeyPrefix is the prefix for server cooldown keys.
	ServerCooldownKeyPrefix = "server:cooldown:"
	// PlayerServerCountPrefix is the prefix for player server count keys.
	PlayerServerCountPrefix = "player:servers:"
)

// ServerCache handles server-related caching operations.
type ServerCache struct {
	client *Client
}

func NewServerCache(client *Client) *ServerCache {
	return &ServerCache{client: client}
}

func (c *ServerCache) GetOwner(ctx context.Context, ip netip.Addr) (*uuid.UUID, error) {
	field := ip.String()

	value, err := c.client.HGet(ctx, ServerOwnershipKey, field)
	if err != nil {
		// Key doesn't exist, return nil (unowned)
		return nil, nil
	}

	if value == "unowned" {
		return nil, nil
	}

	ownerID, err := uuid.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("invalid owner ID in cache: %w", err)
	}

	return &ownerID, nil
}

// Sets the owner of a server in cache.
func (c *ServerCache) SetOwner(ctx context.Context, ip netip.Addr, ownerID *uuid.UUID) error {
	field := ip.String()

	var value string
	if ownerID == nil {
		value = "unowned"
	} else {
		value = ownerID.String()
	}

	return c.client.HSet(ctx, ServerOwnershipKey, field, value)
}

// Removes the owner entry for a server.
func (c *ServerCache) RemoveOwner(ctx context.Context, ip netip.Addr) error {
	field := ip.String()

	return c.client.HDel(ctx, ServerOwnershipKey, field)
}

// Gets the cooldown end time for a server.
func (c *ServerCache) GetCooldown(ctx context.Context, ip netip.Addr) (*time.Time, error) {
	key := ServerCooldownKeyPrefix + ip.String()

	value, err := c.client.Get(ctx, key)
	if err != nil {
		return nil, nil
	}

	cooldownTime, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, fmt.Errorf("invalid cooldown time in cache: %w", err)
	}

	return &cooldownTime, nil
}

// Sets the cooldown for a server.
func (c *ServerCache) SetCooldown(ctx context.Context, ip netip.Addr, cooldownUntil time.Time, ttl time.Duration) error {
	key := ServerCooldownKeyPrefix + ip.String()
	value := cooldownUntil.Format(time.RFC3339)

	// Add a small buffer to TTL to ensure cooldown expires after the actual time
	if ttl == 0 {
		ttl = time.Until(cooldownUntil) + time.Minute
	}

	return c.client.Set(ctx, key, value, ttl)
}

func (c *ServerCache) IsOnCooldown(ctx context.Context, ip netip.Addr) (bool, error) {
	cooldownTime, err := c.GetCooldown(ctx, ip)
	if err != nil {
		return false, err
	}

	if cooldownTime == nil {
		return false, nil
	}

	return time.Now().Before(*cooldownTime), nil
}

// Gets the cached server count for a player.
func (c *ServerCache) GetPlayerServerCount(ctx context.Context, playerID uuid.UUID) (int64, error) {
	key := PlayerServerCountPrefix + playerID.String()

	value, err := c.client.Get(ctx, key)
	if err != nil {
		return 0, nil
	}

	var count int64
	fmt.Sscanf(value, "%d", &count)

	return count, nil
}

func (c *ServerCache) SetPlayerServerCount(ctx context.Context, playerID uuid.UUID, count int64) error {
	key := PlayerServerCountPrefix + playerID.String()

	return c.client.Set(ctx, key, count, 0) // No expiration, updated on changes
}

func (c *ServerCache) IncrementPlayerServerCount(ctx context.Context, playerID uuid.UUID, delta int64) error {
	key := PlayerServerCountPrefix + playerID.String()
	_, err := c.client.IncrBy(ctx, key, delta)

	return err
}

func (c *ServerCache) InvalidatePlayerServerCount(ctx context.Context, playerID uuid.UUID) error {
	key := PlayerServerCountPrefix + playerID.String()

	return c.client.Del(ctx, key)
}
