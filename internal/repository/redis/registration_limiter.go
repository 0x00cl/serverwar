// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package redis

import (
	"context"
	"errors"
	"serverwar/internal/gameerrors"
	"time"

	"github.com/redis/go-redis/v9"
)

// RegistrationLimiter handles IP-based registration rate limiting.
type RegistrationLimiter struct {
	client *redis.Client
	window time.Duration
}

func NewRegistrationLimiter(client *redis.Client, window time.Duration) *RegistrationLimiter {
	return &RegistrationLimiter{
		client: client,
		window: window,
	}
}

// GetRegistrationByIP checks if an IP has already registered within the window.
func (r *RegistrationLimiter) GetRegistrationByIP(ctx context.Context, ip string) (string, error) {
	key := "registration:" + ip

	result, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}

	if err != nil {
		return "", gameerrors.Internal(err)
	}

	return result, nil
}

func (r *RegistrationLimiter) RecordRegistration(ctx context.Context, ip string, playerID string) error {
	key := "registration:" + ip

	return r.client.Set(ctx, key, playerID, r.window).Err()
}

func (r *RegistrationLimiter) DeleteRegistration(ctx context.Context, ip string) error {
	key := "registration:" + ip

	return r.client.Del(ctx, key).Err()
}
