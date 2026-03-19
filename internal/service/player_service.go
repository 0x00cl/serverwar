// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3/log"
	"github.com/google/uuid"

	"serverwar/internal/config"
	"serverwar/internal/domain"
	"serverwar/internal/gameerrors"
	"serverwar/internal/repository/postgres"
	"serverwar/internal/repository/redis"
)

type PlayerService struct {
	db                  *postgres.DB
	playerRepo          *postgres.PlayerRepository
	serverRepo          *postgres.ServerRepository
	eventRepo           *postgres.EventRepository
	sessionStore        *redis.SessionStore
	registrationLimiter *redis.RegistrationLimiter
	leaderboard         *redis.LeaderboardStore
	config              config.GameConfig
	secConfig           config.SecurityConfig
	blockedUsernames    []string
	blockedWords        []string
}

func NewPlayerService(
	db *postgres.DB,
	playerRepo *postgres.PlayerRepository,
	serverRepo *postgres.ServerRepository,
	eventRepo *postgres.EventRepository,
	sessionStore *redis.SessionStore,
	registrationLimiter *redis.RegistrationLimiter,
	leaderboard *redis.LeaderboardStore,
	cfg config.GameConfig,
	securityCfg config.SecurityConfig,
) (*PlayerService, error) {
	// Load blocked words from file
	blockedUsernames, blockedWords, err := config.LoadBlockedWords(securityCfg.BlockedWordsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load blocked words: %w", err)
	}

	return &PlayerService{
		db:                  db,
		playerRepo:          playerRepo,
		serverRepo:          serverRepo,
		eventRepo:           eventRepo,
		sessionStore:        sessionStore,
		registrationLimiter: registrationLimiter,
		leaderboard:         leaderboard,
		config:              cfg,
		secConfig:           securityCfg,
		blockedUsernames:    blockedUsernames,
		blockedWords:        blockedWords,
	}, nil
}

// RegisterPlayerRequest contains the data needed to register a new player.
type RegisterPlayerRequest struct {
	// Alpha numeric username between 3 and 50 characters
	Username string `example:"hacker123" json:"username" validate:"required,min=3,max=50,alphanum"`
}

// RegisterPlayerResponse contains the result of player registration.
type RegisterPlayerResponse struct {
	// Unique player identifier
	PlayerID string `example:"550e8400-e29b-41d4-a716-446655440000" json:"player_id"`
	// Player username
	Username string `example:"hacker123" json:"username"`
	// API Key to authenticate (save this - it won't be shown again)
	APIKey string `example:"a1b2c3d4e5f6..." json:"api_key"`
	// Initial servers assigned to the player
	InitialServers []string `example:"192.168.1.1,192.168.1.2,192.168.1.3" json:"initial_servers"`
	// Account creation timestamp
	CreatedAt string `example:"2024-01-15T10:30:00Z" json:"created_at"`
	// Protection period end time
	ProtectionUntil string `example:"2024-01-15T11:00:00Z" json:"protection_until"`
}

func (s *PlayerService) Register(ctx context.Context, req RegisterPlayerRequest, clientIP string) (*RegisterPlayerResponse, error) {
	if s.isUsernameBlocked(req.Username) {
		return nil, domain.ErrUsernameDisallowed
	}

	// Check IP-based registration limit
	if s.registrationLimiter != nil {
		existingPlayerID, err := s.registrationLimiter.GetRegistrationByIP(ctx, clientIP)
		if err == nil && existingPlayerID != "" {
			return nil, domain.ErrRegistrationLimited
		} else if err != nil {
			return nil, err
		}
	}

	apiKey, apiKeyHash, err := generateAPIKey(s.secConfig.APIKeySecret)
	if err != nil {
		return nil, err
	}

	player := domain.NewPlayer(req.Username, apiKeyHash, s.config.ProtectionDuration)

	// Begin transaction for atomic registration (username check + create + server assignment)
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return nil, gameerrors.Internal(fmt.Errorf("failed to begin transaction: %w", err))
	}
	defer tx.Rollback(ctx)

	// Check if username is already taken (within transaction for consistency)
	var exists int
	err = tx.QueryRow(ctx, "SELECT 1 FROM players WHERE username = $1", req.Username).Scan(&exists)
	if err == nil {
		return nil, domain.ErrUsernameTaken
	}

	// Create player within transaction
	_, err = tx.Exec(ctx,
		`INSERT INTO players (id, api_key_hash, username, created_at, last_active_at, is_active, protection_until)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		player.ID, player.APIKeyHash, player.Username, player.CreatedAt, player.LastActiveAt, player.IsActive, player.ProtectionUntil,
	)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	// Get random unowned servers and assign within transaction
	rows, err := tx.Query(ctx,
		`SELECT ip FROM servers WHERE owner_id IS NULL ORDER BY RANDOM() LIMIT $1 FOR UPDATE SKIP LOCKED`,
		s.config.InitialServers,
	)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	var ips []netip.Addr
	for rows.Next() {
		var ip netip.Addr
		if err := rows.Scan(&ip); err != nil {
			rows.Close()
			return nil, gameerrors.Internal(err)
		}
		ips = append(ips, ip)
	}
	rows.Close()

	if len(ips) < s.config.InitialServers {
		return nil, domain.ErrInsufficientServers
	}

	now := time.Now()
	ipStrings := make([]string, len(ips))
	for i, ip := range ips {
		ipStrings[i] = ip.String()
	}

	_, err = tx.Exec(ctx,
		`UPDATE servers SET owner_id = $1, captured_at = $2 WHERE ip = ANY($3) AND owner_id IS NULL`,
		player.ID, now, ipStrings,
	)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, gameerrors.Internal(err)
	}

	// Post-commit non-critical operations (outside transaction)
	if s.registrationLimiter != nil {
		err := s.registrationLimiter.RecordRegistration(ctx, clientIP, player.ID.String())
		if err != nil {
			log.Error(err)
		}
	}

	// Update leaderboard with initial server count
	if s.leaderboard != nil {
		err := s.leaderboard.UpdateScore(ctx, player.ID, int64(s.config.InitialServers))
		if err != nil {
			log.Warnf("Failed to update leaderboard for player %s: %v", player.ID, err)
		}
	}

	event := domain.NewGameEvent(
		domain.EventTypePlayerRegistered,
		domain.AggregateTypePlayer,
		player.ID.String(),
		map[string]any{
			"player_id":   player.ID.String(),
			"username":    player.Username,
			"initial_ips": ipsToStrings(ips),
		},
	)
	if err := s.eventRepo.Append(ctx, event); err != nil {
		log.Warnf("Failed to record player_registered event: %v", err)
	}

	session := &redis.Session{
		PlayerID:  player.ID,
		Username:  player.Username,
		CreatedAt: time.Now(),
	}
	if err := s.sessionStore.Create(ctx, apiKeyHash, session); err != nil {
		log.Warnf("Warning: failed to create session: %v", err)
	}

	return &RegisterPlayerResponse{
		PlayerID:        player.ID.String(),
		Username:        player.Username,
		APIKey:          apiKey,
		InitialServers:  ipsToStrings(ips),
		CreatedAt:       player.CreatedAt.Format(time.RFC3339),
		ProtectionUntil: player.ProtectionUntil.Format(time.RFC3339),
	}, nil
}

// GetPlayer retrieves a player by ID.
func (s *PlayerService) GetPlayer(ctx context.Context, playerID uuid.UUID) (*domain.Player, error) {
	player, err := s.playerRepo.GetByID(ctx, playerID)
	if err != nil {
		return nil, err
	}

	if err := s.playerRepo.UpdateLastActive(ctx, playerID); err != nil {
		return nil, err
	}

	return player, nil
}

func (s *PlayerService) GetPlayerByAPIKey(ctx context.Context, apiKeyHash string) (*domain.Player, error) {
	session, err := s.sessionStore.Get(ctx, apiKeyHash)
	if err == nil {
		return s.playerRepo.GetByID(ctx, session.PlayerID)
	}

	player, err := s.playerRepo.GetByAPIKeyHash(ctx, apiKeyHash)
	if err != nil {
		return nil, err
	}

	session = &redis.Session{
		PlayerID:  player.ID,
		Username:  player.Username,
		CreatedAt: time.Now(),
	}
	_ = s.sessionStore.Create(ctx, apiKeyHash, session)

	return player, nil
}

func (s *PlayerService) DeactivatePlayer(ctx context.Context, playerID uuid.UUID) error {
	player, err := s.playerRepo.GetByID(ctx, playerID)
	if err != nil {
		return err
	}

	// Release all servers owned by the player before deactivation
	if err := s.serverRepo.ReleaseByOwner(ctx, playerID); err != nil {
		return err
	}

	if err := s.playerRepo.Deactivate(ctx, playerID); err != nil {
		return err
	}

	// Remove from leaderboard
	if s.leaderboard != nil {
		_ = s.leaderboard.RemovePlayer(ctx, playerID)
	}

	_ = s.sessionStore.Delete(ctx, player.APIKeyHash)

	return nil
}

type PlayerStats struct {
	// Number of servers owned
	ServerCount int64 `example:"30" json:"server_count"`
	// Rank
	Rank int64 `example:"42" json:"rank"`
}

func (s *PlayerService) GetPlayerStats(ctx context.Context, playerID uuid.UUID) (*PlayerStats, error) {
	count, err := s.playerRepo.GetServerCount(ctx, playerID)
	if err != nil {
		return nil, err
	}

	return &PlayerStats{
		ServerCount: count,
	}, nil
}

func generateAPIKey(apiSecretKey string) (string, string, error) {
	bytes := make([]byte, 64)
	if _, err := rand.Read(bytes); err != nil {
		return "", "", gameerrors.Wrap(err, "generate_key_error", "Failed to generate API Key", 500)
	}

	apiKey := hex.EncodeToString(bytes)

	// Use HMAC-SHA256 with a secret key
	mac := hmac.New(sha256.New, []byte(apiSecretKey))
	mac.Write([]byte(apiKey))
	apiKeyHash := hex.EncodeToString(mac.Sum(nil))

	return apiKey, apiKeyHash, nil
}

func ipsToStrings(ips []netip.Addr) []string {
	result := make([]string, len(ips))
	for i, ip := range ips {
		result[i] = ip.String()
	}

	return result
}

func (s *PlayerService) isUsernameBlocked(username string) bool {
	lowered := strings.ToLower(username)

	for _, blocked := range s.blockedWords {
		if strings.Contains(lowered, blocked) {
			return true
		}
	}

	return slices.Contains(s.blockedUsernames, lowered)
}
