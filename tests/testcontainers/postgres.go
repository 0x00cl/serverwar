package testcontainers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// PostgresContainer holds the test PostgreSQL container.
type PostgresContainer struct {
	Container      *postgres.PostgresContainer
	ConnString     string
	MigrationsPath string
}

// SetupPostgresContainer creates and starts a PostgreSQL test container.
func SetupPostgresContainer(ctx context.Context, t *testing.T) (*PostgresContainer, error) {
	t.Helper()

	// Get the absolute path to migrations directory
	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get working directory: %w", err)
	}

	// Find migrations directory (might be in parent dir if running from tests/)
	migrationsPath := filepath.Join(wd, "migrations")
	if _, err := os.Stat(migrationsPath); os.IsNotExist(err) {
		// Try parent directory
		migrationsPath = filepath.Join(wd, "..", "migrations")
	}

	if _, err := os.Stat(migrationsPath); os.IsNotExist(err) {
		// Try project root
		migrationsPath = filepath.Join(wd, "../../migrations")
	}

	// Verify migrations directory exists
	if _, err := os.Stat(migrationsPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("migrations directory not found: %s", migrationsPath)
	}

	// Create PostgreSQL container
	dbContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("serverwar_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start postgres container: %w", err)
	}

	// Get connection string
	connString, err := dbContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = dbContainer.Terminate(ctx)

		return nil, fmt.Errorf("failed to get connection string: %w", err)
	}

	return &PostgresContainer{
		Container:      dbContainer,
		ConnString:     connString,
		MigrationsPath: migrationsPath,
	}, nil
}

// Terminate stops and removes the PostgreSQL container.
func (p *PostgresContainer) Terminate(ctx context.Context, t *testing.T) {
	t.Helper()

	if p.Container != nil {
		err := p.Container.Terminate(ctx)
		if err != nil {
			t.Logf("failed to terminate postgres container: %v", err)
		}
	}
}
