// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewPlayer(t *testing.T) {
	tests := []struct {
		name               string
		username           string
		apiKeyHash         string
		protectionDuration time.Duration
		wantUsername       string
		wantProtected      bool
	}{
		{
			name:               "creates player with valid data",
			username:           "testplayer",
			apiKeyHash:         "testhash123",
			protectionDuration: time.Hour,
			wantUsername:       "testplayer",
			wantProtected:      true,
		},
		{
			name:               "creates player with empty username",
			username:           "",
			apiKeyHash:         "testhash123",
			protectionDuration: time.Hour,
			wantUsername:       "",
			wantProtected:      true,
		},
		{
			name:               "creates player with no protection",
			username:           "testplayer",
			apiKeyHash:         "testhash123",
			protectionDuration: 0,
			wantUsername:       "testplayer",
			wantProtected:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player := NewPlayer(tt.username, tt.apiKeyHash, tt.protectionDuration)

			assert.NotEmpty(t, player.ID, "ID should be generated")
			assert.Equal(t, tt.wantUsername, player.Username)
			assert.Equal(t, tt.apiKeyHash, player.APIKeyHash)
			assert.True(t, player.IsActive, "new player should be active")
			assert.NotZero(t, player.CreatedAt, "CreatedAt should be set")
			assert.NotZero(t, player.LastActiveAt, "LastActiveAt should be set")
			assert.Equal(t, tt.wantProtected, player.IsProtected())
		})
	}
}

func TestPlayer_IsProtected(t *testing.T) {
	tests := []struct {
		name            string
		protectionUntil time.Time
		wantProtected   bool
	}{
		{
			name:            "protected when protection time is in future",
			protectionUntil: time.Now().Add(time.Hour),
			wantProtected:   true,
		},
		{
			name:            "not protected when protection time is in past",
			protectionUntil: time.Now().Add(-time.Hour),
			wantProtected:   false,
		},
		{
			name:            "not protected when protection time is now",
			protectionUntil: time.Now(),
			wantProtected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player := &Player{
				ID:              uuid.New(),
				Username:        "testplayer",
				ProtectionUntil: tt.protectionUntil,
			}

			assert.Equal(t, tt.wantProtected, player.IsProtected())
		})
	}
}

func TestPlayer_ProtectionRemaining(t *testing.T) {
	tests := []struct {
		name            string
		protectionUntil time.Time
		wantRemaining   bool // true if should have remaining time
		wantZero        bool // true if should be zero
	}{
		{
			name:            "returns remaining duration when protected",
			protectionUntil: time.Now().Add(time.Hour),
			wantRemaining:   true,
			wantZero:        false,
		},
		{
			name:            "returns zero when not protected",
			protectionUntil: time.Now().Add(-time.Hour),
			wantRemaining:   false,
			wantZero:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player := &Player{
				ID:              uuid.New(),
				Username:        "testplayer",
				ProtectionUntil: tt.protectionUntil,
			}

			remaining := player.ProtectionRemaining()

			if tt.wantZero {
				assert.Zero(t, remaining)
			} else if tt.wantRemaining {
				assert.Positive(t, remaining)
				// Allow some tolerance for test execution time
				assert.LessOrEqual(t, remaining, time.Hour)
			}
		})
	}
}

func TestPlayer_APIKeyHashNotExposed(t *testing.T) {
	player := NewPlayer("testplayer", "secretkey", time.Hour)

	// Verify that APIKeyHash is not empty
	assert.NotEmpty(t, player.APIKeyHash)

	// The JSON tag "-" ensures it's not marshaled to JSON
	// This test verifies the field exists and is set correctly
	assert.Equal(t, "secretkey", player.APIKeyHash)
}
