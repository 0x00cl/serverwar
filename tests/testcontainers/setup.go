package testcontainers

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"serverwar/internal/config"
	"serverwar/internal/repository/postgres"
	"serverwar/internal/repository/redis"
)

// TestContainers holds both test containers.
type TestContainers struct {
	Postgres    *PostgresContainer
	Redis       *RedisContainer
	DB          *postgres.DB
	RedisClient *redis.Client
}

// SetupTestContainers creates and starts both PostgreSQL and Redis test containers.
func SetupTestContainers(ctx context.Context, t *testing.T) (*TestContainers, error) {
	t.Helper()

	// Setup PostgreSQL
	pgContainer, err := SetupPostgresContainer(ctx, t)
	if err != nil {
		return nil, fmt.Errorf("failed to setup postgres: %w", err)
	}

	// Setup Redis
	redisContainer, err := SetupRedisContainer(ctx, t)
	if err != nil {
		pgContainer.Terminate(ctx, t)

		return nil, fmt.Errorf("failed to setup redis: %w", err)
	}

	// Create database connection pool
	dbConfig := config.DatabaseConfig{
		URL:         pgContainer.ConnString,
		MaxConns:    10,
		MinConns:    2,
		MaxIdleTime: 5 * 60, // 5 minutes in seconds
	}

	db, err := postgres.New(dbConfig)
	if err != nil {
		pgContainer.Terminate(ctx, t)
		redisContainer.Terminate(ctx, t)

		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Run migrations
	if err := runMigrations(pgContainer.ConnString, pgContainer.MigrationsPath); err != nil {
		db.Close()
		pgContainer.Terminate(ctx, t)
		redisContainer.Terminate(ctx, t)

		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create Redis client
	redisConfig := config.RedisConfig{
		URL:        redisContainer.ConnString,
		MaxRetries: 3,
	}

	redisClient, err := redis.New(redisConfig)
	if err != nil {
		db.Close()
		pgContainer.Terminate(ctx, t)
		redisContainer.Terminate(ctx, t)

		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &TestContainers{
		Postgres:    pgContainer,
		Redis:       redisContainer,
		DB:          db,
		RedisClient: redisClient,
	}, nil
}

// Terminate stops and removes all containers.
func (tc *TestContainers) Terminate(ctx context.Context, t *testing.T) {
	t.Helper()

	if tc.DB != nil {
		tc.DB.Close()
	}

	if tc.RedisClient != nil {
		tc.RedisClient.Close()
	}

	if tc.Postgres != nil {
		tc.Postgres.Terminate(ctx, t)
	}

	if tc.Redis != nil {
		tc.Redis.Terminate(ctx, t)
	}
}

// runMigrations runs database migrations on the test database.
func runMigrations(connString, migrationsPath string) error {
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return fmt.Errorf("failed to create connection pool: %w", err)
	}
	defer pool.Close()

	// Convert pgxpool to database/sql connection for goose
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	if err := goose.Up(sqlDB, migrationsPath); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

// CleanupTables truncates all tables in the test database.
func (tc *TestContainers) CleanupTables(ctx context.Context, t *testing.T) {
	t.Helper()

	tables := []string{"game_events", "servers", "players"}
	for _, table := range tables {
		_, err := tc.DB.Pool.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
		if err != nil {
			t.Logf("failed to truncate table %s: %v", table, err)
		}
	}
}

// CleanupRedis clears all keys in the test Redis.
func (tc *TestContainers) CleanupRedis(ctx context.Context, t *testing.T) {
	t.Helper()

	if tc.RedisClient != nil {
		err := tc.RedisClient.GetClient().FlushAll(ctx).Err()
		if err != nil {
			t.Logf("failed to flush redis: %v", err)
		}
	}
}
