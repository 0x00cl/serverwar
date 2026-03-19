// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import (
	"context"
	"net/netip"
	"time"

	"github.com/google/uuid"
)

// Server represents a virtual server (IPv4 address) in the game.
type Server struct {
	IP            netip.Addr `json:"ip"`
	OwnerID       *uuid.UUID `json:"owner_id,omitempty"`
	Bandwidth     int        `json:"bandwidth"`  // Attack power
	CPUMemory     int        `json:"cpu_memory"` // Defense power
	CapturedAt    *time.Time `json:"captured_at,omitempty"`
	CooldownUntil time.Time  `json:"cooldown_until"`           // Time until server cannot be attacked
	LastAttackAt  *time.Time `json:"last_attack_at,omitempty"` // Time when server last attacked
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"` // Maintained by DB trigger (update_updated_at_column)
}

// ServerWithOwner includes owner information.
type ServerWithOwner struct {
	Server

	OwnerUsername string `json:"owner_username,omitempty"`
}

// ServerRepository defines the interface for server data operations.
type ServerRepository interface {
	// Create creates a new server
	Create(ctx context.Context, server *Server) error

	// GetByIP retrieves a server by IP address
	GetByIP(ctx context.Context, ip netip.Addr) (*Server, error)

	// GetByOwner retrieves all servers owned by a player
	GetByOwner(ctx context.Context, ownerID uuid.UUID) ([]*Server, error)

	// GetUnowned retrieves unowned servers with pagination
	GetUnowned(ctx context.Context, limit, offset int) ([]*Server, error)

	// GetAll retrieves all servers with pagination
	GetAll(ctx context.Context, limit, offset int) ([]*ServerWithOwner, error)

	// CountByOwner returns the number of servers owned by a player
	CountByOwner(ctx context.Context, ownerID uuid.UUID) (int64, error)

	// CountTotal returns the total number of servers
	CountTotal(ctx context.Context) (int64, error)

	// CountUnowned returns the number of unowned servers
	CountUnowned(ctx context.Context) (int64, error)

	// UpdateOwner updates the owner of a server (for captures)
	UpdateOwner(ctx context.Context, ip netip.Addr, newOwnerID *uuid.UUID, cooldownUntil time.Time) error

	// UpdateCooldown updates the cooldown timestamp for a server
	UpdateCooldown(ctx context.Context, ip netip.Addr, cooldownUntil time.Time) error

	// UpdateLastAttackAt updates the last attack timestamp for a server
	UpdateLastAttackAt(ctx context.Context, ip netip.Addr, lastAttackAt time.Time) error

	// GetRandomUnowned retrieves random unowned servers
	GetRandomUnowned(ctx context.Context, count int) ([]*Server, error)

	// AssignToPlayer assigns servers to a player (for initial allocation)
	AssignToPlayer(ctx context.Context, ips []netip.Addr, playerID uuid.UUID, capturedAt time.Time) error
}

func NewServer(ip netip.Addr, bandwidth, cpuMemory int) *Server {
	now := time.Now()

	return &Server{
		IP:            ip,
		OwnerID:       nil,
		Bandwidth:     bandwidth,
		CPUMemory:     cpuMemory,
		CapturedAt:    nil,
		CooldownUntil: now,
		LastAttackAt:  nil,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func (s *Server) IsOwned() bool {
	return s.OwnerID != nil
}

func (s *Server) IsOnCooldown() bool {
	return time.Now().Before(s.CooldownUntil)
}

func (s *Server) CooldownRemaining() time.Duration {
	if s.IsOnCooldown() {
		return time.Until(s.CooldownUntil)
	}

	return 0
}

// Checks if a player can attack this server.
func (s *Server) CanBeAttackedBy(attackerID uuid.UUID, captureProtectionDuration time.Duration) bool {
	// Can't attack your own server
	if s.OwnerID != nil && *s.OwnerID == attackerID {
		return false
	}

	if s.IsUnderCaptureProtection(captureProtectionDuration) {
		return false
	}

	return true
}

func (s *Server) IsUnderCaptureProtection(captureProtectionDuration time.Duration) bool {
	if s.CapturedAt == nil {
		return false
	}

	return time.Since(*s.CapturedAt) < captureProtectionDuration
}

func (s *Server) CaptureProtectionRemaining(captureProtectionDuration time.Duration) time.Duration {
	if s.CapturedAt == nil {
		return 0
	}

	protectionEnd := s.CapturedAt.Add(captureProtectionDuration)

	remaining := time.Until(protectionEnd)
	if remaining < 0 {
		return 0
	}

	return remaining
}

func (s *Server) CanAttack(attackCooldown time.Duration) bool {
	if s.LastAttackAt == nil {
		return true
	}

	return time.Since(*s.LastAttackAt) >= attackCooldown
}

func (s *Server) AttackCooldownRemaining(attackCooldown time.Duration) time.Duration {
	if s.LastAttackAt == nil {
		return 0
	}

	cooldownEnd := s.LastAttackAt.Add(attackCooldown)

	remaining := time.Until(cooldownEnd)
	if remaining < 0 {
		return 0
	}

	return remaining
}

func (s *Server) CanBeCapturedBy(attackerBandwidth int) bool {
	return attackerBandwidth >= s.CPUMemory
}
