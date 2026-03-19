// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serverwar/internal/domain"
	"serverwar/internal/gameerrors"
)

// PlayerRepository implements domain.PlayerRepository for PostgreSQL.
type PlayerRepository struct {
	db *pgxpool.Pool
}

func NewPlayerRepository(db *pgxpool.Pool) *PlayerRepository {
	return &PlayerRepository{db: db}
}

func (r *PlayerRepository) Create(ctx context.Context, player *domain.Player) error {
	query := `
		INSERT INTO players (id, api_key_hash, username, created_at, last_active_at, is_active, protection_until)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		player.ID,
		player.APIKeyHash,
		player.Username,
		player.CreatedAt,
		player.LastActiveAt,
		player.IsActive,
		player.ProtectionUntil,
	)
	if err != nil {
		return gameerrors.Internal(err)
	}

	return nil
}

func (r *PlayerRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Player, error) {
	query := `
		SELECT id, api_key_hash, username, created_at, last_active_at, is_active, protection_until
		FROM players
		WHERE id = $1
	`

	player := &domain.Player{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&player.ID,
		&player.APIKeyHash,
		&player.Username,
		&player.CreatedAt,
		&player.LastActiveAt,
		&player.IsActive,
		&player.ProtectionUntil,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPlayerNotFound
	}

	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	return player, nil
}

func (r *PlayerRepository) GetByAPIKeyHash(ctx context.Context, hash string) (*domain.Player, error) {
	query := `
		SELECT id, api_key_hash, username, created_at, last_active_at, is_active, protection_until
		FROM players
		WHERE api_key_hash = $1
	`

	player := &domain.Player{}
	err := r.db.QueryRow(ctx, query, hash).Scan(
		&player.ID,
		&player.APIKeyHash,
		&player.Username,
		&player.CreatedAt,
		&player.LastActiveAt,
		&player.IsActive,
		&player.ProtectionUntil,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPlayerNotFound
	}

	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	return player, nil
}

func (r *PlayerRepository) GetByUsername(ctx context.Context, username string) (*domain.Player, error) {
	query := `
		SELECT id, api_key_hash, username, created_at, last_active_at, is_active, protection_until
		FROM players
		WHERE username = $1
	`

	player := &domain.Player{}
	err := r.db.QueryRow(ctx, query, username).Scan(
		&player.ID,
		&player.APIKeyHash,
		&player.Username,
		&player.CreatedAt,
		&player.LastActiveAt,
		&player.IsActive,
		&player.ProtectionUntil,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPlayerNotFound
	}

	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	return player, nil
}

func (r *PlayerRepository) UpdateLastActive(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE players
		SET last_active_at = $1
		WHERE id = $2
	`

	_, err := r.db.Exec(ctx, query, time.Now(), id)
	if err != nil {
		return gameerrors.Internal(err)
	}

	return nil
}

func (r *PlayerRepository) Deactivate(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE players
		SET is_active = false
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return gameerrors.Internal(err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrPlayerNotFound
	}

	return nil
}

func (r *PlayerRepository) GetServerCount(ctx context.Context, id uuid.UUID) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM servers
		WHERE owner_id = $1
	`

	var count int64

	err := r.db.QueryRow(ctx, query, id).Scan(&count)
	if err != nil {
		return 0, gameerrors.Internal(err)
	}

	return count, nil
}

func (r *PlayerRepository) CountTotal(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM players`

	var count int64

	err := r.db.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, gameerrors.Internal(err)
	}

	return count, nil
}

// GetByIDs retrieves multiple players by their IDs in a single query.
func (r *PlayerRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*domain.Player, error) {
	if len(ids) == 0 {
		return make(map[uuid.UUID]*domain.Player), nil
	}

	query := `
		SELECT id, api_key_hash, username, created_at, last_active_at, is_active, protection_until
		FROM players
		WHERE id = ANY($1)
	`

	rows, err := r.db.Query(ctx, query, ids)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	players := make(map[uuid.UUID]*domain.Player)
	for rows.Next() {
		player := &domain.Player{}
		err := rows.Scan(
			&player.ID,
			&player.APIKeyHash,
			&player.Username,
			&player.CreatedAt,
			&player.LastActiveAt,
			&player.IsActive,
			&player.ProtectionUntil,
		)
		if err != nil {
			return nil, gameerrors.Internal(err)
		}
		players[player.ID] = player
	}

	if err := rows.Err(); err != nil {
		return nil, gameerrors.Internal(err)
	}

	return players, nil
}
