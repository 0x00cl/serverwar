package testcontainers

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

// RedisContainer holds the test Redis container.
type RedisContainer struct {
	Container  testcontainers.Container
	ConnString string
}

// SetupRedisContainer creates and starts a Redis test container.
func SetupRedisContainer(ctx context.Context, t *testing.T) (*RedisContainer, error) {
	t.Helper()

	// Create Redis container
	redisContainer, err := redis.Run(ctx,
		"redis:8.6-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").
				WithOccurrence(1).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start redis container: %w", err)
	}

	// Get connection string
	connString, err := redisContainer.ConnectionString(ctx)
	if err != nil {
		_ = redisContainer.Terminate(ctx)

		return nil, fmt.Errorf("failed to get connection string: %w", err)
	}

	return &RedisContainer{
		Container:  redisContainer,
		ConnString: connString,
	}, nil
}

// Terminate stops and removes the Redis container.
func (r *RedisContainer) Terminate(ctx context.Context, t *testing.T) {
	t.Helper()

	if r.Container != nil {
		err := r.Container.Terminate(ctx)
		if err != nil {
			t.Logf("failed to terminate redis container: %v", err)
		}
	}
}
