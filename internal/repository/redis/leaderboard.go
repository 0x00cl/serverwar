// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package redis

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

const (
	// LeaderboardKey is the key for the server count leaderboard.
	LeaderboardKey = "leaderboard:servers"
)

// LeaderboardEntry represents a player's position on the leaderboard.
type LeaderboardEntry struct {
	Rank        int64  `json:"rank"`
	PlayerID    string `json:"player_id"`
	Username    string `json:"username"`
	ServerCount int64  `json:"server_count"`
}

// LeaderboardStore handles leaderboard operations in Redis.
type LeaderboardStore struct {
	client *Client
}

func NewLeaderboardStore(client *Client) *LeaderboardStore {
	return &LeaderboardStore{client: client}
}

func (l *LeaderboardStore) UpdateScore(ctx context.Context, playerID uuid.UUID, score int64) error {
	return l.client.ZAdd(ctx, LeaderboardKey, float64(score), playerID.String())
}

func (l *LeaderboardStore) IncrementScore(ctx context.Context, playerID uuid.UUID, delta int64) error {
	return l.client.ZIncrBy(ctx, LeaderboardKey, float64(delta), playerID.String())
}

func (l *LeaderboardStore) GetScore(ctx context.Context, playerID uuid.UUID) (int64, error) {
	score, err := l.client.ZScore(ctx, LeaderboardKey, playerID.String())
	if err != nil {
		return 0, nil
	}

	return int64(score), nil
}

// GetRank gets a player's rank on the leaderboard (1-based, higher score = better rank).
func (l *LeaderboardStore) GetRank(ctx context.Context, playerID uuid.UUID) (int64, error) {
	// ZRevRank gives 0-based rank from highest score, so add 1 for 1-based rank
	rank, err := l.client.ZRevRank(ctx, LeaderboardKey, playerID.String())
	if err != nil {
		return 0, nil
	}

	return rank + 1, nil
}

func (l *LeaderboardStore) GetTopPlayers(ctx context.Context, limit int64) ([]LeaderboardEntry, error) {
	results, err := l.client.ZRangeArgsWithScores(ctx, LeaderboardKey, 0, limit-1)
	if err != nil {
		return nil, fmt.Errorf("failed to get top players: %w", err)
	}

	entries := make([]LeaderboardEntry, len(results))
	for i, z := range results {
		entries[i] = LeaderboardEntry{
			Rank:        int64(i + 1),
			PlayerID:    z.Member.(string),
			ServerCount: int64(z.Score),
		}
	}

	return entries, nil
}

// GetPlayersAroundRank gets players around a specific rank.
func (l *LeaderboardStore) GetPlayersAroundRank(ctx context.Context, rank int64, rangeSize int64) ([]LeaderboardEntry, error) {
	start := max(rank-rangeSize/2-1, 0)

	end := start + rangeSize - 1

	results, err := l.client.ZRangeArgsWithScores(ctx, LeaderboardKey, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get players around rank: %w", err)
	}

	entries := make([]LeaderboardEntry, len(results))
	for i, z := range results {
		entries[i] = LeaderboardEntry{
			Rank:        start + int64(i) + 1,
			PlayerID:    z.Member.(string),
			ServerCount: int64(z.Score),
		}
	}

	return entries, nil
}

func (l *LeaderboardStore) RemovePlayer(ctx context.Context, playerID uuid.UUID) error {
	return l.client.ZRem(ctx, LeaderboardKey, playerID.String())
}

func (l *LeaderboardStore) RemoveAll(ctx context.Context) error {
	return l.client.Del(ctx, LeaderboardKey)
}

func (l *LeaderboardStore) GetTotalPlayers(ctx context.Context) (int64, error) {
	return l.client.ZCard(ctx, LeaderboardKey)
}

// AtomicUpdateScore uses Lua script to atomically update score.
func (l *LeaderboardStore) AtomicUpdateScore(ctx context.Context, playerID uuid.UUID, delta int64) (int64, error) {
	script := `
		local current = redis.call('ZSCORE', KEYS[1], ARGV[1])
		if current then
			redis.call('ZINCRBY', KEYS[1], ARGV[2], ARGV[1])
			return current + tonumber(ARGV[2])
		else
			redis.call('ZADD', KEYS[1], ARGV[2], ARGV[1])
			return tonumber(ARGV[2])
		end
	`

	result, err := l.client.Eval(ctx, script, []string{LeaderboardKey}, playerID.String(), delta)
	if err != nil {
		return 0, fmt.Errorf("failed to atomic update score: %w", err)
	}

	score, ok := result.(int64)
	if !ok {
		// Try float64 conversion
		if f, ok := result.(float64); ok {
			score = int64(f)
		} else {
			return 0, fmt.Errorf("unexpected result type from Lua script")
		}
	}

	return score, nil
}
