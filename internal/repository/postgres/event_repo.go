// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/bytedance/sonic"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serverwar/internal/domain"
	"serverwar/internal/gameerrors"
)

// EventRepository implements domain.EventRepository for PostgreSQL.
type EventRepository struct {
	db *pgxpool.Pool
}

func NewEventRepository(db *pgxpool.Pool) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Append(ctx context.Context, event *domain.GameEvent) error {
	query := `
		INSERT INTO game_events (event_type, aggregate_id, aggregate_type, payload, metadata, version, occurred_at, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	payloadJSON, err := sonic.Marshal(event.Payload)
	if err != nil {
		return gameerrors.Internal(err)
	}

	var metadataJSON []byte
	if event.Metadata != nil {
		metadataJSON, err = sonic.Marshal(event.Metadata)
		if err != nil {
			return gameerrors.Internal(err)
		}
	}

	err = r.db.QueryRow(ctx, query,
		event.EventType,
		event.AggregateID,
		event.AggregateType,
		payloadJSON,
		metadataJSON,
		event.Version,
		event.OccurredAt,
		event.RecordedAt,
	).Scan(&event.ID)
	if err != nil {
		return gameerrors.Internal(err)
	}

	return nil
}

// Adds a new event within an existing transaction.
func (r *EventRepository) AppendInTx(ctx context.Context, tx any, event *domain.GameEvent) error {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return gameerrors.Internal(nil)
	}

	query := `
		INSERT INTO game_events (event_type, aggregate_id, aggregate_type, payload, metadata, version, occurred_at, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	payloadJSON, err := sonic.Marshal(event.Payload)
	if err != nil {
		return gameerrors.Internal(err)
	}

	var metadataJSON []byte
	if event.Metadata != nil {
		metadataJSON, err = sonic.Marshal(event.Metadata)
		if err != nil {
			return gameerrors.Internal(err)
		}
	}

	err = pgxTx.QueryRow(ctx, query,
		event.EventType,
		event.AggregateID,
		event.AggregateType,
		payloadJSON,
		metadataJSON,
		event.Version,
		event.OccurredAt,
		event.RecordedAt,
	).Scan(&event.ID)
	if err != nil {
		return gameerrors.Internal(err)
	}

	return nil
}

func (r *EventRepository) GetByAggregate(ctx context.Context, aggregateType domain.AggregateType, aggregateID string) ([]*domain.GameEvent, error) {
	query := `
		SELECT id, event_type, aggregate_id, aggregate_type, payload, metadata, version, occurred_at, recorded_at
		FROM game_events
		WHERE aggregate_type = $1 AND aggregate_id = $2
		ORDER BY version ASC
	`

	rows, err := r.db.Query(ctx, query, aggregateType, aggregateID)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	return scanEvents(rows)
}

func (r *EventRepository) GetByAggregateSince(ctx context.Context, aggregateType domain.AggregateType, aggregateID string, sinceVersion int) ([]*domain.GameEvent, error) {
	query := `
		SELECT id, event_type, aggregate_id, aggregate_type, payload, metadata, version, occurred_at, recorded_at
		FROM game_events
		WHERE aggregate_type = $1 AND aggregate_id = $2 AND version > $3
		ORDER BY version ASC
	`

	rows, err := r.db.Query(ctx, query, aggregateType, aggregateID, sinceVersion)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	return scanEvents(rows)
}

func (r *EventRepository) GetRecent(ctx context.Context, limit int) ([]*domain.GameEvent, error) {
	query := `
		SELECT id, event_type, aggregate_id, aggregate_type, payload, metadata, version, occurred_at, recorded_at
		FROM game_events
		ORDER BY occurred_at DESC
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	return scanEvents(rows)
}

func (r *EventRepository) GetByTimeRange(ctx context.Context, start, end time.Time, limit int) ([]*domain.GameEvent, error) {
	query := `
		SELECT id, event_type, aggregate_id, aggregate_type, payload, metadata, version, occurred_at, recorded_at
		FROM game_events
		WHERE occurred_at >= $1 AND occurred_at <= $2
		ORDER BY occurred_at DESC
		LIMIT $3
	`

	rows, err := r.db.Query(ctx, query, start, end, limit)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}
	defer rows.Close()

	return scanEvents(rows)
}

// scanEvents helper function to scan multiple events.
func scanEvents(rows pgx.Rows) ([]*domain.GameEvent, error) {
	var events []*domain.GameEvent

	for rows.Next() {
		event := &domain.GameEvent{}

		var payloadJSON, metadataJSON []byte

		err := rows.Scan(
			&event.ID,
			&event.EventType,
			&event.AggregateID,
			&event.AggregateType,
			&payloadJSON,
			&metadataJSON,
			&event.Version,
			&event.OccurredAt,
			&event.RecordedAt,
		)
		if err != nil {
			return nil, gameerrors.Internal(err)
		}

		err = sonic.Unmarshal(payloadJSON, &event.Payload)
		if err != nil {
			return nil, gameerrors.Internal(err)
		}

		if len(metadataJSON) > 0 {
			err := sonic.Unmarshal(metadataJSON, &event.Metadata)
			if err != nil {
				return nil, gameerrors.Internal(err)
			}
		}

		events = append(events, event)
	}

	err := rows.Err()
	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	return events, nil
}

func (r *EventRepository) GetNextVersion(ctx context.Context, aggregateType domain.AggregateType, aggregateID string) (int, error) {
	query := `
		SELECT COALESCE(MAX(version), 0) + 1
		FROM game_events
		WHERE aggregate_type = $1 AND aggregate_id = $2
	`

	var nextVersion int

	err := r.db.QueryRow(ctx, query, aggregateType, aggregateID).Scan(&nextVersion)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, gameerrors.Internal(err)
	}

	return nextVersion, nil
}

// Gets the next version number within a transaction.
func (r *EventRepository) GetNextVersionInTx(ctx context.Context, tx pgx.Tx, aggregateType domain.AggregateType, aggregateID string) (int, error) {
	query := `
		SELECT COALESCE(MAX(version), 0) + 1
		FROM game_events
		WHERE aggregate_type = $1 AND aggregate_id = $2
	`

	var nextVersion int

	err := tx.QueryRow(ctx, query, aggregateType, aggregateID).Scan(&nextVersion)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, gameerrors.Internal(err)
	}

	return nextVersion, nil
}
