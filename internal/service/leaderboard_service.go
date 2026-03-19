// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3/log"
	"github.com/google/uuid"

	"serverwar/internal/repository/postgres"
	"serverwar/internal/repository/redis"
)

type LeaderboardService struct {
	leaderboard *redis.LeaderboardStore
	playerRepo  *postgres.PlayerRepository
	serverRepo  *postgres.ServerRepository
}

func NewLeaderboardService(
	leaderboard *redis.LeaderboardStore,
	playerRepo *postgres.PlayerRepository,
	serverRepo *postgres.ServerRepository,
) *LeaderboardService {
	return &LeaderboardService{
		leaderboard: leaderboard,
		playerRepo:  playerRepo,
		serverRepo:  serverRepo,
	}
}

// LeaderboardEntry represents a player's position on the leaderboard.
type LeaderboardEntry struct {
	// Rank position
	Rank int64 `example:"1" json:"rank"`
	// Player ID
	PlayerID string `example:"550e8400-e29b-41d4-a716-446655440000" json:"player_id"`
	// Player username
	Username string `example:"hacker123" json:"username"`
	// Number of servers owned
	ServerCount int64 `example:"150" json:"server_count"`
}

// LeaderboardResult contains paginated leaderboard data.
type LeaderboardResult struct {
	// List of leaderboard entries
	Entries []LeaderboardEntry `json:"entries"`
	// Current page
	Page int `example:"1" json:"page"`
	// Items per page
	PerPage int `example:"50" json:"per_page"`
	// Total number of players
	Total int64 `example:"100" json:"total"`
	// Total number of pages
	TotalPages int `json:"total_pages"`
}

// GetLeaderboard retrieves the top players.
func (s *LeaderboardService) GetLeaderboard(ctx context.Context, page, perPage int) (*LeaderboardResult, error) {
	if page < 1 {
		page = 1
	}

	if perPage < 1 || perPage > 100 {
		perPage = 50
	}

	// Get total players
	total, err := s.leaderboard.GetTotalPlayers(ctx)
	if err != nil {
		return nil, err
	}

	// Calculate offset for pagination
	start := int64((page - 1) * perPage)
	end := start + int64(perPage) - 1

	// Get entries from Redis
	entries, err := s.leaderboard.GetTopPlayers(ctx, end+1)
	if err != nil {
		return nil, err
	}

	// Slice for pagination
	if int(start) < len(entries) {
		entries = entries[start:]
	} else {
		entries = []redis.LeaderboardEntry{}
	}

	// Collect all player IDs for batch query
	playerIDs := make([]uuid.UUID, 0, len(entries))
	for _, entry := range entries {
		playerID, err := uuid.Parse(entry.PlayerID)
		if err == nil {
			playerIDs = append(playerIDs, playerID)
		}
	}

	// Batch fetch usernames (single query instead of N queries)
	players, err := s.playerRepo.GetByIDs(ctx, playerIDs)
	if err != nil {
		return nil, err
	}

	// Build result with usernames
	result := make([]LeaderboardEntry, len(entries))
	for i, entry := range entries {
		result[i] = LeaderboardEntry{
			Rank:        entry.Rank,
			PlayerID:    entry.PlayerID,
			ServerCount: entry.ServerCount,
		}

		playerID, err := uuid.Parse(entry.PlayerID)
		if err == nil {
			if player, ok := players[playerID]; ok {
				result[i].Username = player.Username
			}
		}
	}

	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return &LeaderboardResult{
		Entries:    result,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// PlayerRanking contains a player's ranking information.
type PlayerRanking struct {
	// Player's rank position
	Rank int64 `example:"42" json:"rank"`
	// Number of servers owned
	ServerCount int64 `example:"20" json:"server_count"`
	// Total players
	TotalPlayers int64 `example:"100" json:"total_players"`
}

// GetPlayerRanking retrieves a player's ranking.
func (s *LeaderboardService) GetPlayerRanking(ctx context.Context, playerID uuid.UUID) (*PlayerRanking, error) {
	// Get rank from Redis
	rank, err := s.leaderboard.GetRank(ctx, playerID)
	if err != nil {
		rank = 0
	}

	// Get server count from database for accuracy
	serverCount, err := s.serverRepo.CountByOwner(ctx, playerID)
	if err != nil {
		return nil, err
	}

	// Update leaderboard if stale
	cachedScore, _ := s.leaderboard.GetScore(ctx, playerID)
	if cachedScore != serverCount {
		_ = s.leaderboard.UpdateScore(ctx, playerID, serverCount)
	}

	// Get total players
	totalPlayers, err := s.leaderboard.GetTotalPlayers(ctx)
	if err != nil {
		totalPlayers = 0
	}

	return &PlayerRanking{
		Rank:         rank,
		ServerCount:  serverCount,
		TotalPlayers: totalPlayers,
	}, nil
}

// RebuildLeaderboard rebuilds the leaderboard from database.
func (s *LeaderboardService) RebuildLeaderboard(ctx context.Context) error {
	// Clear existing leaderboard
	if err := s.leaderboard.RemoveAll(ctx); err != nil {
		return fmt.Errorf("failed to clear leaderboard: %w", err)
	}

	// Get all player server counts from database
	ownerCounts, err := s.serverRepo.GetAllOwnerServerCounts(ctx)
	if err != nil {
		return fmt.Errorf("failed to get owner server counts: %w", err)
	}

	// Update leaderboard with each player's server count
	for _, oc := range ownerCounts {
		err := s.leaderboard.UpdateScore(ctx, oc.OwnerID, oc.ServerCount)
		if err != nil {
			log.Warnf("Failed to update leaderboard for player %s: %v", oc.OwnerID, err)
		}
	}

	log.Infof("Leaderboard rebuilt with %d players", len(ownerCounts))

	return nil
}
