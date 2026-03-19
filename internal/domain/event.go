// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import (
	"context"
	"time"

	"github.com/bytedance/sonic"
)

type EventType string

const (
	EventTypePlayerRegistered EventType = "player_registered"
	EventTypeServerClaimed    EventType = "server_claimed"
	EventTypeAttackInitiated  EventType = "attack_initiated"
	EventTypeAttackSucceeded  EventType = "attack_succeeded"
	EventTypeAttackFailed     EventType = "attack_failed"
	EventTypePlayerEliminated EventType = "player_eliminated"
	EventTypeGameWon          EventType = "game_won"
)

type AggregateType string

const (
	AggregateTypePlayer AggregateType = "player"
	AggregateTypeServer AggregateType = "server"
	AggregateTypeBattle AggregateType = "battle"
	AggregateTypeGame   AggregateType = "game"
)

type GameEvent struct {
	ID            int64          `json:"id"`
	EventType     EventType      `json:"event_type"`
	AggregateID   string         `json:"aggregate_id"`
	AggregateType AggregateType  `json:"aggregate_type"`
	Payload       map[string]any `json:"payload"`
	Metadata      map[string]any `json:"metadata,omitempty"`
	Version       int            `json:"version"`
	OccurredAt    time.Time      `json:"occurred_at"`
	RecordedAt    time.Time      `json:"recorded_at"`
}

// EventRepository defines the interface for event store operations.
type EventRepository interface {
	// Append adds a new event to the store
	Append(ctx context.Context, event *GameEvent) error

	// AppendInTx adds a new event within an existing transaction
	AppendInTx(tx any, event *GameEvent) error

	// GetByAggregate retrieves all events for an aggregate
	GetByAggregate(ctx context.Context, aggregateType AggregateType, aggregateID string) ([]*GameEvent, error)

	// GetByAggregateSince retrieves events since a specific version
	GetByAggregateSince(ctx context.Context, aggregateType AggregateType, aggregateID string, sinceVersion int) ([]*GameEvent, error)

	// GetRecent retrieves recent events across all aggregates
	GetRecent(ctx context.Context, limit int) ([]*GameEvent, error)

	// GetByTimeRange retrieves events within a time range
	GetByTimeRange(ctx context.Context, start, end time.Time, limit int) ([]*GameEvent, error)
}

func NewGameEvent(eventType EventType, aggregateType AggregateType, aggregateID string, payload map[string]any) *GameEvent {
	now := time.Now()

	return &GameEvent{
		EventType:     eventType,
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		Payload:       payload,
		Version:       1,
		OccurredAt:    now,
		RecordedAt:    now,
	}
}

// WithMetadata adds metadata to the event.
func (e *GameEvent) WithMetadata(metadata map[string]any) *GameEvent {
	e.Metadata = metadata

	return e
}

// WithVersion sets the version of the event.
func (e *GameEvent) WithVersion(version int) *GameEvent {
	e.Version = version

	return e
}

// ToJSON converts the event payload to JSON.
func (e *GameEvent) ToJSON() (string, error) {
	data, err := sonic.Marshal(e.Payload)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
