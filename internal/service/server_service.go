// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"net/netip"
	"time"

	"github.com/google/uuid"

	"serverwar/internal/domain"
	"serverwar/internal/repository/postgres"
)

// ServerService handles server-related business logic.
type ServerService struct {
	serverRepo *postgres.ServerRepository
	playerRepo *postgres.PlayerRepository
}

// NewServerService creates a new server service.
func NewServerService(
	serverRepo *postgres.ServerRepository,
	playerRepo *postgres.PlayerRepository,
) *ServerService {
	return &ServerService{
		serverRepo: serverRepo,
		playerRepo: playerRepo,
	}
}

// ServerDetail contains detailed server information.
type ServerDetail struct {
	// Server IP address
	IP string `example:"192.168.1.100" json:"ip"`
	// Owner player ID (if owned)
	OwnerID *string `example:"550e8400-e29b-41d4-a716-446655440000" json:"owner_id,omitempty"`
	// Owner username (if owned)
	OwnerUsername string `example:"hacker123" json:"owner_username,omitempty"`
	// Server bandwidth (attack power)
	Bandwidth int `example:"100" json:"bandwidth"`
	// Server CPU/Memory (defense power)
	CPUMemory int `example:"100" json:"cpu_memory"`
	// When the server was captured (if owned)
	CapturedAt *string `example:"2024-01-15T10:30:00Z" json:"captured_at,omitempty"`
	// Whether the server is on cooldown
	OnCooldown bool `example:"false" json:"on_cooldown"`
	// Cooldown end timestamp
	CooldownUntil string `example:"2024-01-15T11:00:00Z" json:"cooldown_until"`
}

// GetServer retrieves a server by IP.
func (s *ServerService) GetServer(ctx context.Context, ipStr string) (*ServerDetail, error) {
	ip, err := netip.ParseAddr(ipStr)

	if err != nil {
		return nil, domain.ErrInvalidIP
	}
	// Use JOIN query to fetch server with owner in single query
	server, err := s.serverRepo.GetByIPWithOwner(ctx, ip)
	if err != nil {
		return nil, err
	}

	detail := &ServerDetail{
		IP:            server.IP.String(),
		Bandwidth:     server.Bandwidth,
		CPUMemory:     server.CPUMemory,
		OnCooldown:    server.IsOnCooldown(),
		CooldownUntil: server.CooldownUntil.Format(time.RFC3339),
		OwnerUsername: server.OwnerUsername,
	}

	if server.OwnerID != nil {
		ownerID := server.OwnerID.String()
		detail.OwnerID = &ownerID
	}

	if server.CapturedAt != nil {
		capturedAt := server.CapturedAt.Format(time.RFC3339)
		detail.CapturedAt = &capturedAt
	}

	return detail, nil
}

// ServerListItem contains server information for list views.
type ServerListItem struct {
	// Server IP address
	IP string `example:"192.168.1.100" json:"ip"`
	// Owner player ID (if owned)
	OwnerID string `example:"550e8400-e29b-41d4-a716-446655440000" json:"owner_id,omitempty"`
	// Owner username (if owned)
	OwnerUsername string `example:"hacker123" json:"owner_username,omitempty"`
	// Server bandwidth (attack power)
	Bandwidth int `example:"100" json:"bandwidth"`
	// Server CPU/Memory (defense power)
	CPUMemory int `example:"100" json:"cpu_memory"`
}

// ServerListResult contains paginated server list.
type ServerListResult struct {
	// List of servers
	Servers []ServerListItem `json:"servers"`
	// Total number of servers
	Total int64 `example:"65536" json:"total"`
	// Current page number
	Page int `example:"1" json:"page"`
	// Number of items per page
	PerPage int `example:"50" json:"per_page"`
	// Total number of pages
	TotalPages int `example:"1311" json:"total_pages"`
}

// GetServers retrieves all servers with pagination.
func (s *ServerService) GetServers(ctx context.Context, page, perPage int) (*ServerListResult, error) {
	if page < 1 {
		page = 1
	}

	if perPage < 1 || perPage > 100 {
		perPage = 50
	}

	offset := (page - 1) * perPage

	servers, err := s.serverRepo.GetAll(ctx, perPage, offset)
	if err != nil {
		return nil, err
	}

	total, err := s.serverRepo.CountTotal(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]ServerListItem, len(servers))
	for i, server := range servers {
		items[i] = ServerListItem{
			IP:            server.IP.String(),
			OwnerUsername: server.OwnerUsername,
			Bandwidth:     server.Bandwidth,
			CPUMemory:     server.CPUMemory,
		}
		if server.OwnerID != nil {
			items[i].OwnerID = server.OwnerID.String()
		}
	}

	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return &ServerListResult{
		Servers:    items,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// MyServers represents the player's servers.
type MyServers struct {
	// List of servers owned by the player
	Servers []ServerListItem `json:"servers"`
	// Total count of servers
	Count int `example:"5" json:"count"`
}

// GetPlayerServers retrieves all servers owned by a player.
func (s *ServerService) GetPlayerServers(ctx context.Context, playerID uuid.UUID) (*MyServers, error) {
	servers, err := s.serverRepo.GetByOwner(ctx, playerID)
	if err != nil {
		return nil, err
	}

	items := make([]ServerListItem, len(servers))
	for i, server := range servers {
		items[i] = ServerListItem{
			IP:        server.IP.String(),
			OwnerID:   playerID.String(),
			Bandwidth: server.Bandwidth,
			CPUMemory: server.CPUMemory,
		}
	}

	return &MyServers{Servers: items, Count: len(items)}, nil
}

// GetUnownedServers retrieves unowned servers with pagination.
func (s *ServerService) GetUnownedServers(ctx context.Context, page, perPage int) (*ServerListResult, error) {
	if page < 1 {
		page = 1
	}

	if perPage < 1 || perPage > 100 {
		perPage = 50
	}

	offset := (page - 1) * perPage

	servers, err := s.serverRepo.GetUnowned(ctx, perPage, offset)
	if err != nil {
		return nil, err
	}

	total, err := s.serverRepo.CountUnowned(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]ServerListItem, len(servers))
	for i, server := range servers {
		items[i] = ServerListItem{
			IP:        server.IP.String(),
			Bandwidth: server.Bandwidth,
			CPUMemory: server.CPUMemory,
		}
	}

	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return &ServerListResult{
		Servers:    items,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}
