// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import (
	"testing"
	"time"

	"github.com/bytedance/sonic"
	"github.com/stretchr/testify/assert"
)

func TestNewGameEvent(t *testing.T) {
	tests := []struct {
		name          string
		eventType     EventType
		aggregateType AggregateType
		aggregateID   string
		payload       map[string]any
	}{
		{
			name:          "creates player registered event",
			eventType:     EventTypePlayerRegistered,
			aggregateType: AggregateTypePlayer,
			aggregateID:   "player-123",
			payload: map[string]any{
				"username": "testplayer",
			},
		},
		{
			name:          "creates attack succeeded event",
			eventType:     EventTypeAttackSucceeded,
			aggregateType: AggregateTypeBattle,
			aggregateID:   "battle-456",
			payload: map[string]any{
				"attacker_id": "player-123",
				"target_ip":   "10.0.0.1",
			},
		},
		{
			name:          "creates event with nil payload",
			eventType:     EventTypeGameWon,
			aggregateType: AggregateTypeGame,
			aggregateID:   "game-789",
			payload:       nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := NewGameEvent(tt.eventType, tt.aggregateType, tt.aggregateID, tt.payload)

			assert.Equal(t, tt.eventType, event.EventType)
			assert.Equal(t, tt.aggregateType, event.AggregateType)
			assert.Equal(t, tt.aggregateID, event.AggregateID)
			assert.Equal(t, tt.payload, event.Payload)
			assert.Equal(t, 1, event.Version, "new event should have version 1")
			assert.NotZero(t, event.OccurredAt, "OccurredAt should be set")
			assert.NotZero(t, event.RecordedAt, "RecordedAt should be set")
		})
	}
}

func TestGameEvent_WithMetadata(t *testing.T) {
	event := NewGameEvent(
		EventTypePlayerRegistered,
		AggregateTypePlayer,
		"player-123",
		map[string]any{"username": "test"},
	)

	metadata := map[string]any{
		"source":  "api",
		"version": "1.0",
	}

	result := event.WithMetadata(metadata)

	assert.Equal(t, event, result, "should return the same event")
	assert.Equal(t, metadata, event.Metadata)
}

func TestGameEvent_WithVersion(t *testing.T) {
	event := NewGameEvent(
		EventTypePlayerRegistered,
		AggregateTypePlayer,
		"player-123",
		map[string]any{"username": "test"},
	)

	result := event.WithVersion(5)

	assert.Equal(t, event, result, "should return the same event")
	assert.Equal(t, 5, event.Version)
}

func TestGameEvent_ToJSON(t *testing.T) {
	tests := []struct {
		name    string
		payload map[string]any
		wantErr bool
	}{
		{
			name: "converts simple payload to JSON",
			payload: map[string]any{
				"username": "testplayer",
				"count":    42,
			},
			wantErr: false,
		},
		{
			name: "converts nested payload to JSON",
			payload: map[string]any{
				"player": map[string]any{
					"id":       "123",
					"username": "test",
				},
				"servers": []string{"10.0.0.1", "10.0.0.2"},
			},
			wantErr: false,
		},
		{
			name:    "handles nil payload",
			payload: nil,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := NewGameEvent(
				EventTypePlayerRegistered,
				AggregateTypePlayer,
				"player-123",
				tt.payload,
			)

			jsonStr, err := event.ToJSON()

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, jsonStr)

				// Verify it's valid JSON
				var parsed map[string]any

				err = sonic.Unmarshal([]byte(jsonStr), &parsed)
				assert.NoError(t, err)
			}
		})
	}
}

func TestEventTypes(t *testing.T) {
	// Test that all event types are defined correctly
	eventTypes := map[EventType]string{
		EventTypePlayerRegistered: "player_registered",
		EventTypeServerClaimed:    "server_claimed",
		EventTypeAttackInitiated:  "attack_initiated",
		EventTypeAttackSucceeded:  "attack_succeeded",
		EventTypeAttackFailed:     "attack_failed",
		EventTypePlayerEliminated: "player_eliminated",
		EventTypeGameWon:          "game_won",
	}

	for et, expected := range eventTypes {
		assert.Equal(t, expected, string(et))
	}
}

func TestAggregateTypes(t *testing.T) {
	// Test that all aggregate types are defined correctly
	aggregateTypes := map[AggregateType]string{
		AggregateTypePlayer: "player",
		AggregateTypeServer: "server",
		AggregateTypeBattle: "battle",
		AggregateTypeGame:   "game",
	}

	for at, expected := range aggregateTypes {
		assert.Equal(t, expected, string(at))
	}
}

func TestGameEvent_Timestamps(t *testing.T) {
	before := time.Now()
	event := NewGameEvent(
		EventTypePlayerRegistered,
		AggregateTypePlayer,
		"player-123",
		nil,
	)
	after := time.Now()

	// Verify timestamps are within reasonable range
	assert.True(t, event.OccurredAt.After(before) || event.OccurredAt.Equal(before))
	assert.True(t, event.OccurredAt.Before(after) || event.OccurredAt.Equal(after))
	assert.True(t, event.RecordedAt.After(before) || event.RecordedAt.Equal(before))
	assert.True(t, event.RecordedAt.Before(after) || event.RecordedAt.Equal(after))
}
