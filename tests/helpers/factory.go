package helpers

import (
	"net/netip"
	"time"

	"github.com/google/uuid"

	"serverwar/internal/domain"
)

// PlayerOption is a function that modifies a Player.
type PlayerOption func(*domain.Player)

// NewTestPlayer creates a new Player for testing with default values.
func NewTestPlayer(opts ...PlayerOption) *domain.Player {
	player := &domain.Player{
		ID:              uuid.New(),
		Username:        "testplayer",
		APIKeyHash:      "testhash123456789",
		CreatedAt:       time.Now(),
		LastActiveAt:    time.Now(),
		IsActive:        true,
		ProtectionUntil: time.Now().Add(time.Hour),
	}

	for _, opt := range opts {
		opt(player)
	}

	return player
}

// WithUsername sets the username for a test player.
func WithUsername(username string) PlayerOption {
	return func(p *domain.Player) {
		p.Username = username
	}
}

// WithAPIKeyHash sets the API key hash for a test player.
func WithAPIKeyHash(hash string) PlayerOption {
	return func(p *domain.Player) {
		p.APIKeyHash = hash
	}
}

// WithProtection sets the protection status for a test player.
func WithProtection(protected bool) PlayerOption {
	return func(p *domain.Player) {
		if protected {
			p.ProtectionUntil = time.Now().Add(time.Hour)
		} else {
			p.ProtectionUntil = time.Now().Add(-time.Hour)
		}
	}
}

// WithProtectionUntil sets the protection until time for a test player.
func WithProtectionUntil(t time.Time) PlayerOption {
	return func(p *domain.Player) {
		p.ProtectionUntil = t
	}
}

// WithActive sets the active status for a test player.
func WithActive(active bool) PlayerOption {
	return func(p *domain.Player) {
		p.IsActive = active
	}
}

// WithPlayerID sets the ID for a test player.
func WithPlayerID(id uuid.UUID) PlayerOption {
	return func(p *domain.Player) {
		p.ID = id
	}
}

// ServerOption is a function that modifies a Server.
type ServerOption func(*domain.Server)

// NewTestServer creates a new Server for testing with default values.
func NewTestServer(opts ...ServerOption) *domain.Server {
	ip, _ := netip.ParseAddr("10.0.0.1")
	now := time.Now()

	server := &domain.Server{
		IP:            ip,
		OwnerID:       nil,
		Bandwidth:     100,
		CPUMemory:     100,
		CapturedAt:    nil,
		CooldownUntil: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	for _, opt := range opts {
		opt(server)
	}

	return server
}

// WithIP sets the IP for a test server.
func WithIP(ipStr string) ServerOption {
	return func(s *domain.Server) {
		ip, _ := netip.ParseAddr(ipStr)
		s.IP = ip
	}
}

// WithOwner sets the owner for a test server.
func WithOwner(ownerID uuid.UUID) ServerOption {
	return func(s *domain.Server) {
		s.OwnerID = &ownerID
		now := time.Now()
		s.CapturedAt = &now
	}
}

// WithNoOwner sets the server as unowned.
func WithNoOwner() ServerOption {
	return func(s *domain.Server) {
		s.OwnerID = nil
		s.CapturedAt = nil
	}
}

// WithBandwidth sets the bandwidth for a test server.
func WithBandwidth(bandwidth int) ServerOption {
	return func(s *domain.Server) {
		s.Bandwidth = bandwidth
	}
}

// WithCPUMemory sets the CPU/memory for a test server.
func WithCPUMemory(cpuMemory int) ServerOption {
	return func(s *domain.Server) {
		s.CPUMemory = cpuMemory
	}
}

// WithCooldown sets the cooldown for a test server.
func WithCooldown(duration time.Duration) ServerOption {
	return func(s *domain.Server) {
		s.CooldownUntil = time.Now().Add(duration)
	}
}

// WithCooldownUntil sets the cooldown until time for a test server.
func WithCooldownUntil(t time.Time) ServerOption {
	return func(s *domain.Server) {
		s.CooldownUntil = t
	}
}

// WithNoCooldown removes the cooldown from a test server.
func WithNoCooldown() ServerOption {
	return func(s *domain.Server) {
		s.CooldownUntil = time.Now().Add(-time.Hour)
	}
}

// EventOption is a function that modifies a GameEvent.
type EventOption func(*domain.GameEvent)

// NewTestEvent creates a new GameEvent for testing with default values.
func NewTestEvent(opts ...EventOption) *domain.GameEvent {
	event := domain.NewGameEvent(
		domain.EventTypePlayerRegistered,
		domain.AggregateTypePlayer,
		uuid.New().String(),
		map[string]any{
			"test": "data",
		},
	)

	for _, opt := range opts {
		opt(event)
	}

	return event
}

// WithEventType sets the event type.
func WithEventType(eventType domain.EventType) EventOption {
	return func(e *domain.GameEvent) {
		e.EventType = eventType
	}
}

// WithAggregate sets the aggregate type and ID.
func WithAggregate(aggType domain.AggregateType, aggID string) EventOption {
	return func(e *domain.GameEvent) {
		e.AggregateType = aggType
		e.AggregateID = aggID
	}
}

// WithPayload sets the payload for the event.
func WithPayload(payload map[string]any) EventOption {
	return func(e *domain.GameEvent) {
		e.Payload = payload
	}
}

// GenerateAPIKey generates a test API key.
func GenerateAPIKey() string {
	return "test_api_key_" + uuid.New().String()
}

// GenerateAPIKeyHash generates a test API key hash.
func GenerateAPIKeyHash() string {
	return "test_hash_" + uuid.New().String()[:16]
}

// CreateTestPlayers creates multiple test players.
func CreateTestPlayers(count int) []*domain.Player {
	players := make([]*domain.Player, count)
	for i := range count {
		players[i] = NewTestPlayer(WithUsername("player" + string(rune('0'+i))))
	}

	return players
}

// CreateTestServers creates multiple test servers.
func CreateTestServers(count int, ownerID *uuid.UUID) []*domain.Server {
	servers := make([]*domain.Server, count)
	for i := range count {
		ip := netip.AddrFrom4([4]byte{10, 0, byte(i / 256), byte(i % 256)})

		opts := []ServerOption{WithIP(ip.String())}
		if ownerID != nil {
			opts = append(opts, WithOwner(*ownerID))
		}

		servers[i] = NewTestServer(opts...)
	}

	return servers
}
