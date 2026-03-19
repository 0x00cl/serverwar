// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serverwar/internal/domain"
	"serverwar/internal/gameerrors"
)

// ServerRepository implements domain.ServerRepository for PostgreSQL.
type ServerRepository struct {
	db *pgxpool.Pool
}

func NewServerRepository(db *pgxpool.Pool) *ServerRepository {
	return &ServerRepository{db: db}
}

func (r *ServerRepository) Create(ctx context.Context, server *domain.Server) error {
	query := `
		INSERT INTO servers (ip, owner_id, bandwidth, cpu_memory, captured_at, cooldown_until, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(ctx, query,
		server.IP,
		server.OwnerID,
		server.Bandwidth,
		server.CPUMemory,
		server.CapturedAt,
		server.CooldownUntil,
		server.CreatedAt,
		server.UpdatedAt,
	)
	if err != nil {
		return gameerrors.Internal(err)
	}

	return nil
}

// scanServer scans a single server row into a domain.Server.
func scanServer(scanner interface{ Scan(...any) error }) (*domain.Server, error) {
	server := &domain.Server{}
	err := scanner.Scan(
		&server.IP,
		&server.OwnerID,
		&server.Bandwidth,
		&server.CPUMemory,
		&server.CapturedAt,
		&server.CooldownUntil,
		&server.LastAttackAt,
		&server.CreatedAt,
		&server.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return server, nil
}

// scanServerRows scans multiple rows into a slice of domain.Server pointers.
func scanServerRows(rows pgx.Rows) ([]*domain.Server, error) {
	var servers []*domain.Server
	for rows.Next() {
		server, err := scanServer(rows)
		if err != nil {
			return nil, gameerrors.Internal(err)
		}
		servers = append(servers, server)
	}
	if err := rows.Err(); err != nil {
		return nil, gameerrors.Internal(err)
	}
	return servers, nil
}

func (r *ServerRepository) GetByIP(ctx context.Context, ip netip.Addr) (*domain.Server, error) {
	query := `
		SELECT ip, owner_id, bandwidth, cpu_memory, captured_at, cooldown_until, last_attack_at, created_at, updated_at
		FROM servers
		WHERE ip = $1
	`

	server, err := scanServer(r.db.QueryRow(ctx, query, ip.String()))

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrServerNotFound
	}

	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	return server, nil
}

// GetByIPWithOwner retrieves a server by IP with owner information in a single JOIN query.
func (r *ServerRepository) GetByIPWithOwner(ctx context.Context, ip netip.Addr) (*domain.ServerWithOwner, error) {
	query := `
		SELECT s.ip, s.owner_id, s.bandwidth, s.cpu_memory, s.captured_at,
		       s.cooldown_until, s.last_attack_at, s.created_at, s.updated_at,
		       p.username as owner_username
		FROM servers s
		LEFT JOIN players p ON s.owner_id = p.id
		WHERE s.ip = $1
	`

	server := &domain.ServerWithOwner{}
	var ownerUsername sql.NullString

	err := r.db.QueryRow(ctx, query, ip.String()).Scan(
		&server.IP,
		&server.OwnerID,
		&server.Bandwidth,
		&server.CPUMemory,
		&server.CapturedAt,
		&server.CooldownUntil,
		&server.LastAttackAt,
		&server.CreatedAt,
		&server.UpdatedAt,
		&ownerUsername,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrServerNotFound
	}

	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	if ownerUsername.Valid {
		server.OwnerUsername = ownerUsername.String
	}

	return server, nil
}

func (r *ServerRepository) GetByOwner(ctx context.Context, ownerID uuid.UUID) ([]*domain.Server, error) {
	query := `
		SELECT ip, owner_id, bandwidth, cpu_memory, captured_at, cooldown_until, last_attack_at, created_at, updated_at
		FROM servers
		WHERE owner_id = $1
		ORDER BY ip
	`

	rows, err := r.db.Query(ctx, query, ownerID)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	return scanServerRows(rows)
}

// Retrieves unowned servers with pagination.
func (r *ServerRepository) GetUnowned(ctx context.Context, limit, offset int) ([]*domain.Server, error) {
	query := `
		SELECT ip, owner_id, bandwidth, cpu_memory, captured_at, cooldown_until, last_attack_at, created_at, updated_at
		FROM servers
		WHERE owner_id IS NULL
		ORDER BY ip
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	return scanServerRows(rows)
}

// Retrieves all servers with pagination and owner info.
func (r *ServerRepository) GetAll(ctx context.Context, limit, offset int) ([]*domain.ServerWithOwner, error) {
	query := `
		SELECT s.ip, s.owner_id, s.bandwidth, s.cpu_memory, s.captured_at, s.cooldown_until, s.last_attack_at, s.created_at, s.updated_at,
		       p.username as owner_username
		FROM servers s
		LEFT JOIN players p ON s.owner_id = p.id
		ORDER BY s.ip
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	var servers []*domain.ServerWithOwner

	for rows.Next() {
		server := &domain.ServerWithOwner{}

		var ownerUsername sql.NullString
		err := rows.Scan(
			&server.IP,
			&server.OwnerID,
			&server.Bandwidth,
			&server.CPUMemory,
			&server.CapturedAt,
			&server.CooldownUntil,
			&server.LastAttackAt,
			&server.CreatedAt,
			&server.UpdatedAt,
			&ownerUsername,
		)
		if err != nil {
			return nil, gameerrors.Internal(err)
		}

		if ownerUsername.Valid {
			server.OwnerUsername = ownerUsername.String
		}

		servers = append(servers, server)
	}

	return servers, nil
}

func (r *ServerRepository) CountByOwner(ctx context.Context, ownerID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM servers WHERE owner_id = $1`

	var count int64

	err := r.db.QueryRow(ctx, query, ownerID).Scan(&count)
	if err != nil {
		return 0, gameerrors.Internal(err)
	}

	return count, nil
}

func (r *ServerRepository) CountTotal(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM servers`

	var count int64

	err := r.db.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, gameerrors.Internal(err)
	}

	return count, nil
}

func (r *ServerRepository) CountUnowned(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM servers WHERE owner_id IS NULL`

	var count int64

	err := r.db.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, gameerrors.Internal(err)
	}

	return count, nil
}

// Updates the owner of a server (for captures).
func (r *ServerRepository) UpdateOwner(ctx context.Context, ip netip.Addr, newOwnerID *uuid.UUID, cooldownUntil time.Time) error {
	query := `
		UPDATE servers
		SET owner_id = $1, captured_at = $2, cooldown_until = $3
		WHERE ip = $4
	`

	var capturedAt *time.Time

	if newOwnerID != nil {
		now := time.Now()
		capturedAt = &now
	}

	result, err := r.db.Exec(ctx, query, newOwnerID, capturedAt, cooldownUntil, ip.String())
	if err != nil {
		return gameerrors.Internal(err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrServerNotFound
	}

	return nil
}

func (r *ServerRepository) UpdateCooldown(ctx context.Context, ip netip.Addr, cooldownUntil time.Time) error {
	query := `
		UPDATE servers
		SET cooldown_until = $1
		WHERE ip = $2
	`

	result, err := r.db.Exec(ctx, query, cooldownUntil, ip.String())
	if err != nil {
		return gameerrors.Internal(err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrServerNotFound
	}

	return nil
}

func (r *ServerRepository) UpdateLastAttackAt(ctx context.Context, ip netip.Addr, lastAttackAt time.Time) error {
	query := `
		UPDATE servers
		SET last_attack_at = $1
		WHERE ip = $2
	`

	result, err := r.db.Exec(ctx, query, lastAttackAt, ip.String())
	if err != nil {
		return gameerrors.Internal(err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrServerNotFound
	}

	return nil
}

// Updates the last attack timestamp within a transaction.
func (r *ServerRepository) UpdateLastAttackAtInTx(ctx context.Context, tx pgx.Tx, ip netip.Addr, lastAttackAt time.Time) error {
	query := `
		UPDATE servers
		SET last_attack_at = $1
		WHERE ip = $2
	`

	result, err := tx.Exec(ctx, query, lastAttackAt, ip.String())
	if err != nil {
		return gameerrors.Internal(err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrServerNotFound
	}

	return nil
}

func (r *ServerRepository) GetRandomUnowned(ctx context.Context, count int) ([]*domain.Server, error) {
	query := `
		SELECT ip, owner_id, bandwidth, cpu_memory, captured_at, cooldown_until, last_attack_at, created_at, updated_at
		FROM servers
		WHERE owner_id IS NULL
		ORDER BY RANDOM()
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, count)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	return scanServerRows(rows)
}

// Assigns servers to a player (for initial allocation).
func (r *ServerRepository) AssignToPlayer(ctx context.Context, ips []netip.Addr, playerID uuid.UUID, capturedAt time.Time) error {
	query := `
		UPDATE servers
		SET owner_id = $1, captured_at = $2
		WHERE ip = ANY($3) AND owner_id IS NULL
	`

	// Convert IPs to strings for PostgreSQL
	ipStrings := make([]string, len(ips))
	for i, ip := range ips {
		ipStrings[i] = ip.String()
	}

	result, err := r.db.Exec(ctx, query, playerID, capturedAt, ipStrings)
	if err != nil {
		return gameerrors.Internal(err)
	}

	if int(result.RowsAffected()) != len(ips) {
		return gameerrors.Internal(fmt.Errorf("expected to assign %d servers, but only %d were available", len(ips), result.RowsAffected()))
	}

	return nil
}

// Retrieves a server with row-level lock for atomic operations.
func (r *ServerRepository) GetForUpdate(ctx context.Context, tx pgx.Tx, ip netip.Addr) (*domain.Server, error) {
	query := `
		SELECT ip, owner_id, bandwidth, cpu_memory, captured_at, cooldown_until, last_attack_at, created_at, updated_at
		FROM servers
		WHERE ip = $1
		FOR UPDATE
	`

	server, err := scanServer(tx.QueryRow(ctx, query, ip.String()))

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrServerNotFound
	}

	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	return server, nil
}

// Updates the cooldown timestamp within a transaction.
func (r *ServerRepository) UpdateCooldownInTx(ctx context.Context, tx pgx.Tx, ip netip.Addr, cooldownUntil time.Time) error {
	query := `
		UPDATE servers
		SET cooldown_until = $1
		WHERE ip = $2
	`

	result, err := tx.Exec(ctx, query, cooldownUntil, ip.String())
	if err != nil {
		return gameerrors.Internal(err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrServerNotFound
	}

	return nil
}

// Updates the owner within a transaction.
func (r *ServerRepository) UpdateOwnerInTx(ctx context.Context, tx pgx.Tx, ip netip.Addr, newOwnerID *uuid.UUID, cooldownUntil time.Time) error {
	query := `
		UPDATE servers
		SET owner_id = $1, captured_at = $2, cooldown_until = $3
		WHERE ip = $4
	`

	var capturedAt *time.Time

	if newOwnerID != nil {
		now := time.Now()
		capturedAt = &now
	}

	result, err := tx.Exec(ctx, query, newOwnerID, capturedAt, cooldownUntil, ip.String())
	if err != nil {
		return gameerrors.Internal(err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrServerNotFound
	}

	return nil
}

// Returns the number of servers owned by a player within a transaction
// This ensures consistent reads when checking elimination/win conditions.
func (r *ServerRepository) CountByOwnerInTx(ctx context.Context, tx pgx.Tx, ownerID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM servers WHERE owner_id = $1`

	var count int64

	err := tx.QueryRow(ctx, query, ownerID).Scan(&count)
	if err != nil {
		return 0, gameerrors.Internal(err)
	}

	return count, nil
}

// Returns the total number of servers within a transaction
// This ensures consistent reads when checking win conditions.
func (r *ServerRepository) CountTotalInTx(ctx context.Context, tx pgx.Tx) (int64, error) {
	query := `SELECT COUNT(*) FROM servers`

	var count int64

	err := tx.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, gameerrors.Internal(err)
	}

	return count, nil
}

type OwnerServerCount struct {
	OwnerID     uuid.UUID
	ServerCount int64
}

// Returns all player server counts
// This is used for rebuilding the leaderboard.
func (r *ServerRepository) GetAllOwnerServerCounts(ctx context.Context) ([]OwnerServerCount, error) {
	query := `
		SELECT owner_id, COUNT(*) as server_count
		FROM servers
		WHERE owner_id IS NOT NULL
		GROUP BY owner_id
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	var results []OwnerServerCount

	for rows.Next() {
		var osc OwnerServerCount
		err := rows.Scan(&osc.OwnerID, &osc.ServerCount)
		if err != nil {
			return nil, gameerrors.Internal(err)
		}

		results = append(results, osc)
	}

	if err := rows.Err(); err != nil {
		return nil, gameerrors.Internal(err)
	}

	return results, nil
}

// ReleaseByOwner releases all servers owned by a player (sets owner_id to NULL).
// Used when a player is deactivated.
func (r *ServerRepository) ReleaseByOwner(ctx context.Context, ownerID uuid.UUID) error {
	query := `
		UPDATE servers
		SET owner_id = NULL, captured_at = NULL
		WHERE owner_id = $1
	`

	_, err := r.db.Exec(ctx, query, ownerID)
	if err != nil {
		return gameerrors.Internal(err)
	}

	return nil
}
