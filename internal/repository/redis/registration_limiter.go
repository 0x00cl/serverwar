// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package redis

import (
	"context"
	"errors"
	"serverwar/internal/gameerrors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RegistrationLimiter handles IP-based registration rate limiting.
type RegistrationLimiter struct {
	client *redis.Client
	window time.Duration
	limit  int
}

func NewRegistrationLimiter(client *redis.Client, window time.Duration, limit int) *RegistrationLimiter {
	return &RegistrationLimiter{
		client: client,
		window: window,
		limit:  limit,
	}
}

// GetRegistrationCount returns the number of registrations for an IP within the window.
func (r *RegistrationLimiter) GetRegistrationCount(ctx context.Context, ip string) (int, error) {
	key := "registration:" + ip

	result, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}

	if err != nil {
		return 0, gameerrors.Internal(err)
	}

	count, err := strconv.Atoi(result)
	if err != nil {
		return 0, gameerrors.Internal(err)
	}

	return count, nil
}

// RecordRegistration increments the registration count for an IP.
func (r *RegistrationLimiter) RecordRegistration(ctx context.Context, ip string) error {
	key := "registration:" + ip

	// Use INCR to atomically increment the count
	count, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return gameerrors.Internal(err)
	}

	// If this is the first increment, set the expiration
	if count == 1 {
		err = r.client.Expire(ctx, key, r.window).Err()
		if err != nil {
			return gameerrors.Internal(err)
		}
	}

	return nil
}

func (r *RegistrationLimiter) DeleteRegistration(ctx context.Context, ip string) error {
	key := "registration:" + ip

	return r.client.Del(ctx, key).Err()
}
