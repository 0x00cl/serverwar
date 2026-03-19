// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import (
	"net/netip"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewServer(t *testing.T) {
	tests := []struct {
		name      string
		ip        string
		bandwidth int
		cpuMemory int
	}{
		{
			name:      "creates server with valid data",
			ip:        "10.0.0.1",
			bandwidth: 100,
			cpuMemory: 100,
		},
		{
			name:      "creates server with custom stats",
			ip:        "192.168.1.1",
			bandwidth: 200,
			cpuMemory: 150,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, _ := netip.ParseAddr(tt.ip)
			server := NewServer(ip, tt.bandwidth, tt.cpuMemory)

			assert.Equal(t, ip, server.IP)
			assert.Equal(t, tt.bandwidth, server.Bandwidth)
			assert.Equal(t, tt.cpuMemory, server.CPUMemory)
			assert.Nil(t, server.OwnerID, "new server should have no owner")
			assert.Nil(t, server.CapturedAt, "new server should not have captured_at")
			assert.NotZero(t, server.CreatedAt, "CreatedAt should be set")
			assert.NotZero(t, server.UpdatedAt, "UpdatedAt should be set")
			assert.NotZero(t, server.CooldownUntil, "CooldownUntil should be set")
		})
	}
}

func TestServer_IsOwned(t *testing.T) {
	ownerID := uuid.New()

	tests := []struct {
		name      string
		ownerID   *uuid.UUID
		wantOwned bool
	}{
		{
			name:      "owned when owner_id is set",
			ownerID:   &ownerID,
			wantOwned: true,
		},
		{
			name:      "not owned when owner_id is nil",
			ownerID:   nil,
			wantOwned: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := &Server{
				IP:      mustParseAddr("10.0.0.1"),
				OwnerID: tt.ownerID,
			}

			assert.Equal(t, tt.wantOwned, server.IsOwned())
		})
	}
}

func TestServer_IsOnCooldown(t *testing.T) {
	tests := []struct {
		name           string
		cooldownUntil  time.Time
		wantOnCooldown bool
	}{
		{
			name:           "on cooldown when time is in future",
			cooldownUntil:  time.Now().Add(time.Hour),
			wantOnCooldown: true,
		},
		{
			name:           "not on cooldown when time is in past",
			cooldownUntil:  time.Now().Add(-time.Hour),
			wantOnCooldown: false,
		},
		{
			name:           "not on cooldown when time is now",
			cooldownUntil:  time.Now(),
			wantOnCooldown: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := &Server{
				IP:            mustParseAddr("10.0.0.1"),
				CooldownUntil: tt.cooldownUntil,
			}

			assert.Equal(t, tt.wantOnCooldown, server.IsOnCooldown())
		})
	}
}

func TestServer_CooldownRemaining(t *testing.T) {
	tests := []struct {
		name          string
		cooldownUntil time.Time
		wantRemaining bool
		wantZero      bool
	}{
		{
			name:          "returns remaining duration when on cooldown",
			cooldownUntil: time.Now().Add(5 * time.Minute),
			wantRemaining: true,
			wantZero:      false,
		},
		{
			name:          "returns zero when not on cooldown",
			cooldownUntil: time.Now().Add(-time.Hour),
			wantRemaining: false,
			wantZero:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := &Server{
				IP:            mustParseAddr("10.0.0.1"),
				CooldownUntil: tt.cooldownUntil,
			}

			remaining := server.CooldownRemaining()

			if tt.wantZero {
				assert.Zero(t, remaining)
			} else if tt.wantRemaining {
				assert.Positive(t, remaining)
				assert.LessOrEqual(t, remaining, 5*time.Minute)
			}
		})
	}
}

func TestServer_CanBeAttackedBy(t *testing.T) {
	player1ID := uuid.New()
	player2ID := uuid.New()
	captureProtectionDuration := 2 * time.Minute

	tests := []struct {
		name          string
		serverOwner   *uuid.UUID
		capturedAt    *time.Time
		attackerID    uuid.UUID
		wantCanAttack bool
	}{
		{
			name:          "can attack unowned server",
			serverOwner:   nil,
			capturedAt:    nil,
			attackerID:    player1ID,
			wantCanAttack: true,
		},
		{
			name:          "can attack server owned by another player",
			serverOwner:   &player2ID,
			capturedAt:    nil,
			attackerID:    player1ID,
			wantCanAttack: true,
		},
		{
			name:          "cannot attack own server",
			serverOwner:   &player1ID,
			capturedAt:    nil,
			attackerID:    player1ID,
			wantCanAttack: false,
		},
		{
			name:        "cannot attack server under capture protection",
			serverOwner: nil,
			capturedAt: func() *time.Time {
				t := time.Now().Add(-time.Minute)
				return &t
			}(),
			attackerID:    player1ID,
			wantCanAttack: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := &Server{
				IP:         mustParseAddr("10.0.0.1"),
				OwnerID:    tt.serverOwner,
				CapturedAt: tt.capturedAt,
			}

			canAttack := server.CanBeAttackedBy(tt.attackerID, captureProtectionDuration)

			assert.Equal(t, tt.wantCanAttack, canAttack)
		})
	}
}

func TestServer_CanBeCapturedBy(t *testing.T) {
	tests := []struct {
		name              string
		cpuMemory         int
		attackerBandwidth int
		wantCanCapture    bool
	}{
		{
			name:              "can capture when bandwidth equals defense",
			cpuMemory:         100,
			attackerBandwidth: 100,
			wantCanCapture:    true,
		},
		{
			name:              "can capture when bandwidth exceeds defense",
			cpuMemory:         50,
			attackerBandwidth: 100,
			wantCanCapture:    true,
		},
		{
			name:              "cannot capture when bandwidth less than defense",
			cpuMemory:         200,
			attackerBandwidth: 100,
			wantCanCapture:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := &Server{
				IP:        mustParseAddr("10.0.0.1"),
				CPUMemory: tt.cpuMemory,
			}

			canCapture := server.CanBeCapturedBy(tt.attackerBandwidth)

			assert.Equal(t, tt.wantCanCapture, canCapture)
		})
	}
}

// Helper function to parse IP address, panics on error (for test setup).
func mustParseAddr(ip string) netip.Addr {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		panic(err)
	}

	return addr
}
