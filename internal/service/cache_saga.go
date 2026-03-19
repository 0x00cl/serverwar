// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/gofiber/fiber/v3/log"
	"github.com/google/uuid"

	"serverwar/internal/repository/redis"
)

// CacheUpdate represents a single cache update operation.
type CacheUpdate struct {
	Type    string
	Execute func(ctx context.Context) error
}

// CacheUpdateSaga handles cache updates with retry mechanism to ensure eventual consistency.
type CacheUpdateSaga struct {
	serverCache   *redis.ServerCache
	leaderboard   *redis.LeaderboardStore
	maxRetries    int
	retryInterval time.Duration
}

func NewCacheUpdateSaga(serverCache *redis.ServerCache, leaderboard *redis.LeaderboardStore) *CacheUpdateSaga {
	return &CacheUpdateSaga{
		serverCache:   serverCache,
		leaderboard:   leaderboard,
		maxRetries:    3,
		retryInterval: 100 * time.Millisecond,
	}
}

// ExecuteAttackUpdates executes all cache updates for an attack operation with retry mechanism.
func (s *CacheUpdateSaga) ExecuteAttackUpdates(ctx context.Context, targetIP netip.Addr, attackerID uuid.UUID, previousOwnerID *uuid.UUID, cooldownUntil time.Time, attackCooldown time.Duration) error {
	updates := []CacheUpdate{
		{
			Type: "set_owner",
			Execute: func(ctx context.Context) error {
				return s.serverCache.SetOwner(ctx, targetIP, &attackerID)
			},
		},
		{
			Type: "set_cooldown",
			Execute: func(ctx context.Context) error {
				return s.serverCache.SetCooldown(ctx, targetIP, cooldownUntil, attackCooldown*2)
			},
		},
		{
			Type: "increment_attacker_score",
			Execute: func(ctx context.Context) error {
				return s.leaderboard.IncrementScore(ctx, attackerID, 1)
			},
		},
	}

	if previousOwnerID != nil {
		updates = append(updates, CacheUpdate{
			Type: "decrement_previous_owner_score",
			Execute: func(ctx context.Context) error {
				return s.leaderboard.IncrementScore(ctx, *previousOwnerID, -1)
			},
		})
	}

	return s.executeWithRetry(ctx, updates)
}

// executeWithRetry executes cache updates with exponential backoff retry.
func (s *CacheUpdateSaga) executeWithRetry(ctx context.Context, updates []CacheUpdate) error {
	var lastErr error

	for _, update := range updates {
		var err error
		for i := 0; i < s.maxRetries; i++ {
			if err = update.Execute(ctx); err == nil {
				break
			}
			time.Sleep(s.retryInterval * time.Duration(i+1))
		}

		if err != nil {
			lastErr = err
			log.Errorf("Failed to execute cache update %s after %d retries: %v", update.Type, s.maxRetries, err)
		}
	}

	if lastErr != nil {
		return fmt.Errorf("cache update failed: %w", lastErr)
	}

	return nil
}
