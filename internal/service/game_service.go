// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/gofiber/fiber/v3/log"
	"github.com/google/uuid"

	"serverwar/internal/config"
	"serverwar/internal/domain"
	"serverwar/internal/gameerrors"
	"serverwar/internal/repository/postgres"
	"serverwar/internal/repository/redis"
)

type GameService struct {
	db          *postgres.DB
	serverRepo  *postgres.ServerRepository
	playerRepo  *postgres.PlayerRepository
	eventRepo   *postgres.EventRepository
	serverCache *redis.ServerCache
	leaderboard *redis.LeaderboardStore
	config      config.GameConfig
	cacheSaga   *CacheUpdateSaga
}

func NewGameService(
	db *postgres.DB,
	serverRepo *postgres.ServerRepository,
	playerRepo *postgres.PlayerRepository,
	eventRepo *postgres.EventRepository,
	serverCache *redis.ServerCache,
	leaderboard *redis.LeaderboardStore,
	cfg config.GameConfig,
) *GameService {
	return &GameService{
		db:          db,
		serverRepo:  serverRepo,
		playerRepo:  playerRepo,
		eventRepo:   eventRepo,
		serverCache: serverCache,
		leaderboard: leaderboard,
		config:      cfg,
		cacheSaga:   NewCacheUpdateSaga(serverCache, leaderboard),
	}
}

// AttackRequest contains the data needed for an attack
type AttackRequest struct {
	// IP address of the server performing the attack (must be owned by player)
	AttackingIP string `json:"attacking_ip" validate:"required,ipv4" example:"192.168.1.1"`
}

// AttackResult represents the result of an attack
type AttackResult struct {
	// Whether the attack was successful
	Success bool `json:"success" example:"true"`
	// Result message
	Message string `json:"message" example:"Server captured successfully!"`
	// Captured server info (if successful)
	CapturedServer *ServerInfo `json:"captured_server,omitempty"`
	// Previous owner ID (if server was owned)
	PreviousOwnerID string `json:"previous_owner_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Cooldown end timestamp
	CooldownUntil string `json:"cooldown_until" example:"2024-01-15T11:00:00Z"`
	// Remaining cooldown duration
	CooldownRemaining string `json:"cooldown_remaining,omitempty" example:"5m0s"`
}

// ServerInfo represents basic server information
type ServerInfo struct {
	// Server IP address
	IP string `json:"ip" example:"192.168.1.100"`
	// Owner player ID (if owned)
	OwnerID string `json:"owner_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Server bandwidth (attack power)
	Bandwidth int `json:"bandwidth" example:"100"`
	// Server CPU/Memory (defense power)
	CPUMemory int `json:"cpu_memory" example:"100"`
}

// Attack performs an attack on a target server
func (s *GameService) Attack(ctx context.Context, attackerID uuid.UUID, targetIPStr string, req AttackRequest) (*AttackResult, error) {
	targetIP, err := netip.ParseAddr(targetIPStr)
	if err != nil {
		return nil, domain.ErrInvalidIP
	}
	attackingIP, err := netip.ParseAddr(req.AttackingIP)
	if err != nil {
		return nil, domain.ErrInvalidIP
	}

	// Get attacker info and check if they are protected
	attacker, err := s.playerRepo.GetByID(ctx, attackerID)
	if err != nil {
		return nil, err
	}

	if attacker.IsProtected() {
		return &AttackResult{
			Success: false,
			Message: fmt.Sprintf("You cannot attack while under protection. Your protection ends in %s.", attacker.ProtectionRemaining().String()),
		}, nil
	}

	// Start transaction for atomic operation
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Lock the attacking server row for update - validate ownership and check cooldown
	attackingServer, err := s.serverRepo.GetForUpdate(ctx, tx, attackingIP)
	if err != nil {
		return nil, err
	}

	if attackingServer.OwnerID == nil || *attackingServer.OwnerID != attackerID {
		return nil, domain.ErrServerNotOwned
	}

	if attackingServer.IsOnCooldown() {
		remaining := attackingServer.CooldownRemaining()
		return &AttackResult{
			Success:           false,
			Message:           "Your server is on cooldown and cannot attack",
			CooldownRemaining: remaining.String(),
		}, nil
	}

	// Lock the target server row for update
	targetServer, err := s.serverRepo.GetForUpdate(ctx, tx, targetIP)
	if err != nil {
		return nil, err
	}

	// Check if target has an owner and if that owner is protected
	if targetServer.OwnerID != nil {
		targetOwner, err := s.playerRepo.GetByID(ctx, *targetServer.OwnerID)
		if err != nil && !errors.Is(err, domain.ErrPlayerNotFound) {
			return nil, err
		}
		if targetOwner != nil && targetOwner.IsProtected() {
			return &AttackResult{
				Success: false,
				Message: fmt.Sprintf("Cannot attack this player. They are under new player protection for %s.", targetOwner.ProtectionRemaining().String()),
			}, nil
		}
	}

	// Check if player can attack this server
	if !targetServer.CanBeAttackedBy(attackerID, s.config.CaptureProtectionDuration) {
		if targetServer.OwnerID != nil && *targetServer.OwnerID == attackerID {
			return nil, domain.ErrCannotAttackSelf
		}
		if targetServer.IsUnderCaptureProtection(s.config.CaptureProtectionDuration) {
			remaining := targetServer.CaptureProtectionRemaining(s.config.CaptureProtectionDuration)

			attackCooldown := s.config.AttackCooldown
			cooldownUntil := time.Now().Add(attackCooldown)

			if err := s.serverRepo.UpdateCooldown(ctx, attackingIP, cooldownUntil); err != nil {
				return nil, err
			}

			return &AttackResult{
				Success:           false,
				Message:           "Server is under capture protection - you wasted an attack and now have a cooldown penalty",
				CooldownRemaining: remaining.String(),
				CooldownUntil:     cooldownUntil.Format(time.RFC3339),
			}, nil
		}
	}

	if !attackingServer.CanAttack(s.config.AttackCooldown) {
		remaining := attackingServer.AttackCooldownRemaining(s.config.AttackCooldown)
		return &AttackResult{
			Success:           false,
			Message:           "Your server recently attacked and needs to wait before attacking again",
			CooldownRemaining: remaining.String(),
		}, nil
	}

	attackerBandwidth := attackingServer.Bandwidth

	attackCooldown := s.config.AttackCooldown
	cooldownUntil := time.Now().Add(attackCooldown)

	if !targetServer.CanBeCapturedBy(attackerBandwidth) {
		// Attack failed - set cooldown on target server (within transaction to avoid deadlock)
		if err := s.serverRepo.UpdateCooldownInTx(ctx, tx, targetIP, cooldownUntil); err != nil {
			return nil, err
		}

		// Set cooldown on attacking server and mark when it last attacked (within transaction to avoid deadlock)
		if err := s.serverRepo.UpdateCooldownInTx(ctx, tx, attackingIP, cooldownUntil); err != nil {
			return nil, err
		}
		now := time.Now()
		if err := s.serverRepo.UpdateLastAttackAtInTx(ctx, tx, attackingIP, now); err != nil {
			return nil, err
		}

		event := domain.NewGameEvent(
			domain.EventTypeAttackFailed,
			domain.AggregateTypeBattle,
			fmt.Sprintf("%s-%s", attackerID.String(), targetIP.String()),
			map[string]any{
				"attacker_id": attackerID.String(),
				"target_ip":   targetIP.String(),
				"bandwidth":   attackerBandwidth,
				"defense":     targetServer.CPUMemory,
				"success":     false,
			},
		)
		_ = s.eventRepo.AppendInTx(ctx, tx, event)

		if err := tx.Commit(ctx); err != nil {
			return nil, gameerrors.Internal(err)
		}

		return &AttackResult{
			Success: false,
			Message: fmt.Sprintf("Attack repelled! Defender's CPU/memory (%d) exceeded your bandwidth (%d).",
				targetServer.CPUMemory, attackerBandwidth),
			CooldownUntil:     cooldownUntil.Format(time.RFC3339),
			CooldownRemaining: attackCooldown.String(),
		}, nil
	}

	previousOwnerID := targetServer.OwnerID

	if err := s.serverRepo.UpdateOwnerInTx(ctx, tx, targetIP, &attackerID, cooldownUntil); err != nil {
		return nil, err
	}

	// Set cooldown on attacking server and mark when it last attacked (within transaction to avoid deadlock)
	if err := s.serverRepo.UpdateCooldownInTx(ctx, tx, attackingIP, cooldownUntil); err != nil {
		return nil, err
	}
	now := time.Now()
	if err := s.serverRepo.UpdateLastAttackAtInTx(ctx, tx, attackingIP, now); err != nil {
		return nil, err
	}

	event := domain.NewGameEvent(
		domain.EventTypeAttackSucceeded,
		domain.AggregateTypeBattle,
		fmt.Sprintf("%s-%s", attackerID.String(), targetIP.String()),
		map[string]any{
			"attacker_id":    attackerID.String(),
			"target_ip":      targetIP.String(),
			"previous_owner": stringPtrToString(previousOwnerID),
			"bandwidth":      attackerBandwidth,
			"defense":        targetServer.CPUMemory,
			"success":        true,
		},
	)
	_ = s.eventRepo.AppendInTx(ctx, tx, event)

	// Check if previous owner was eliminated (use transaction-aware count for consistency)
	if previousOwnerID != nil {
		remainingServers, err := s.serverRepo.CountByOwnerInTx(ctx, tx, *previousOwnerID)
		if err != nil {
			log.Warnf("Failed to check remaining servers: %v", err)
		} else if remainingServers <= 1 {
			elimEvent := domain.NewGameEvent(
				domain.EventTypePlayerEliminated,
				domain.AggregateTypePlayer,
				previousOwnerID.String(),
				map[string]any{
					"player_id":       previousOwnerID.String(),
					"eliminated_by":   attackerID.String(),
					"final_server_ip": targetIP.String(),
				},
			)
			_ = s.eventRepo.AppendInTx(ctx, tx, elimEvent)
		}
	}

	// Check for win condition (use transaction-aware counts for consistency)
	totalServers, err := s.serverRepo.CountTotalInTx(ctx, tx)
	if err != nil {
		log.Warnf("Failed to check total servers: %v", err)
	}

	attackerServerCount, err := s.serverRepo.CountByOwnerInTx(ctx, tx, attackerID)
	if err != nil {
		log.Warnf("Failed to check attacker server count: %v", err)
	}

	// After this capture, if attacker owns all servers, they win
	if attackerServerCount >= totalServers {
		winEvent := domain.NewGameEvent(
			domain.EventTypeGameWon,
			domain.AggregateTypeGame,
			time.Now().Format("20060102-150405"),
			map[string]any{
				"winner_id":     attackerID.String(),
				"total_servers": totalServers,
			},
		)
		_ = s.eventRepo.AppendInTx(ctx, tx, winEvent)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, gameerrors.Internal(err)
	}

	// Update Redis cache with retry mechanism for eventual consistency
	go func() {
		// Add panic recovery to prevent goroutine crashes from affecting the main process
		defer func() {
			if r := recover(); r != nil {
				log.Errorf("Panic in Redis cache update goroutine: %v", r)
			}
		}()

		bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := s.cacheSaga.ExecuteAttackUpdates(bgCtx, targetIP, attackerID, previousOwnerID, cooldownUntil, s.config.AttackCooldown); err != nil {
			log.Errorf("Failed to update Redis cache after attack: %v", err)
		}
	}()

	return &AttackResult{
		Success: true,
		Message: "Server captured successfully!",
		CapturedServer: &ServerInfo{
			IP:        targetIP.String(),
			OwnerID:   attackerID.String(),
			Bandwidth: targetServer.Bandwidth,
			CPUMemory: targetServer.CPUMemory,
		},
		PreviousOwnerID:   stringPtrToString(previousOwnerID),
		CooldownUntil:     cooldownUntil.Format(time.RFC3339),
		CooldownRemaining: attackCooldown.String(),
	}, nil
}

// ScoutRequest is empty as all needed data is in the URL
type ScoutRequest struct {
}

// ScoutResult represents the result of scouting a server
type ScoutResult struct {
	// Server IP address
	IP string `json:"ip" example:"192.168.1.100"`
	// Owner information (if owned)
	Owner *OwnerInfo `json:"owner,omitempty"`
	// Defense information
	Defense DefenseInfo `json:"defense"`
	// Server status
	Status ServerStatus `json:"status"`
}

// OwnerInfo contains owner information
type OwnerInfo struct {
	// Owner player ID
	ID string `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Owner username
	Username string `json:"username" example:"hacker123"`
}

// DefenseInfo contains defense information
type DefenseInfo struct {
	CPUMemory int `json:"cpu_memory" example:"100"`
}

// ServerStatus contains server status information
type ServerStatus struct {
	// Whether the server is on cooldown
	OnCooldown bool `json:"on_cooldown" example:"false"`
	// Remaining cooldown time (if on cooldown)
	CooldownRemaining string `json:"cooldown_remaining,omitempty" example:"5m0s"`
}

// Scout retrieves information about a server
func (s *GameService) Scout(ctx context.Context, targetIPStr string) (*ScoutResult, error) {
	targetIP, err := netip.ParseAddr(targetIPStr)
	if err != nil {
		return nil, domain.ErrInvalidIP
	}

	server, err := s.serverRepo.GetByIP(ctx, targetIP)
	if err != nil {
		return nil, err
	}

	result := &ScoutResult{
		IP: server.IP.String(),
		Defense: DefenseInfo{
			CPUMemory: server.CPUMemory,
		},
		Status: ServerStatus{
			OnCooldown: server.IsOnCooldown(),
		},
	}

	if server.OwnerID != nil {
		owner, err := s.playerRepo.GetByID(ctx, *server.OwnerID)
		if err == nil {
			result.Owner = &OwnerInfo{
				ID:       owner.ID.String(),
				Username: owner.Username,
			}
		}
	}

	if server.IsOnCooldown() {
		result.Status.CooldownRemaining = server.CooldownRemaining().String()
	}

	return result, nil
}

type GameStatus struct {
	// Total number of servers in the game
	TotalServers int64 `json:"total_servers" example:"65536"`
	// Number of owned servers
	OwnedServers int64 `json:"owned_servers" example:"1000"`
	// Number of unowned servers
	UnownedServers int64 `json:"unowned_servers" example:"64536"`
	// Total number of active players
	TotalPlayers int64 `json:"total_players" example:"50"`
}

// GetGameStatus returns the overall game status
func (s *GameService) GetGameStatus(ctx context.Context) (*GameStatus, error) {
	total, err := s.serverRepo.CountTotal(ctx)
	if err != nil {
		return nil, err
	}

	unowned, err := s.serverRepo.CountUnowned(ctx)
	if err != nil {
		return nil, err
	}

	playerTotal, err := s.playerRepo.CountTotal(ctx)
	if err != nil {
		return nil, err
	}

	return &GameStatus{
		TotalServers:   total,
		OwnedServers:   total - unowned,
		UnownedServers: unowned,
		TotalPlayers:   playerTotal,
	}, nil
}

func stringPtrToString(ptr *uuid.UUID) string {
	if ptr == nil {
		return ""
	}
	return ptr.String()
}
