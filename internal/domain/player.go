// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Player represents a game participant.
type Player struct {
	ID              uuid.UUID `json:"id"`
	Username        string    `json:"username"`
	APIKeyHash      string    `json:"-"` // Never expose in JSON
	CreatedAt       time.Time `json:"created_at"`
	LastActiveAt    time.Time `json:"last_active_at"`
	IsActive        bool      `json:"is_active"`
	ProtectionUntil time.Time `json:"protection_until"`
}

// PlayerRepository defines the interface for player data operations.
type PlayerRepository interface {
	// Create creates a new player
	Create(ctx context.Context, player *Player) error

	// GetByID retrieves a player by ID
	GetByID(ctx context.Context, id uuid.UUID) (*Player, error)

	// GetByAPIKeyHash retrieves a player by their API key hash
	GetByAPIKeyHash(ctx context.Context, hash string) (*Player, error)

	// GetByUsername retrieves a player by username
	GetByUsername(ctx context.Context, username string) (*Player, error)

	// UpdateLastActive updates the player's last active timestamp
	UpdateLastActive(ctx context.Context, id uuid.UUID) error

	// Deactivate marks a player as inactive
	Deactivate(ctx context.Context, id uuid.UUID) error

	// GetServerCount returns the number of servers owned by a player
	GetServerCount(ctx context.Context, id uuid.UUID) (int64, error)

	// CountTotal returns the total number of players
	CountTotal(ctx context.Context) (int64, error)
}

func NewPlayer(username, apiKeyHash string, protectionDuration time.Duration) *Player {
	return &Player{
		ID:              uuid.New(),
		Username:        username,
		APIKeyHash:      apiKeyHash,
		CreatedAt:       time.Now(),
		LastActiveAt:    time.Now(),
		IsActive:        true,
		ProtectionUntil: time.Now().Add(protectionDuration),
	}
}

func (p *Player) IsProtected() bool {
	return time.Now().Before(p.ProtectionUntil)
}

func (p *Player) ProtectionRemaining() time.Duration {
	if !p.IsProtected() {
		return 0
	}

	return time.Until(p.ProtectionUntil)
}
