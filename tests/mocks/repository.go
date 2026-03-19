package mocks

import (
	"context"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"serverwar/internal/domain"
)

// MockPlayerRepository is a mock implementation of domain.PlayerRepository.
type MockPlayerRepository struct {
	mock.Mock
}

// NewMockPlayerRepository creates a new mock player repository.
func NewMockPlayerRepository() *MockPlayerRepository {
	return &MockPlayerRepository{}
}

// Create mocks creating a new player.
func (m *MockPlayerRepository) Create(player *domain.Player) error {
	args := m.Called(player)

	return args.Error(0)
}

// GetByID mocks retrieving a player by ID.
func (m *MockPlayerRepository) GetByID(id uuid.UUID) (*domain.Player, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*domain.Player), args.Error(1)
}

// GetByAPIKeyHash mocks retrieving a player by API key hash.
func (m *MockPlayerRepository) GetByAPIKeyHash(hash string) (*domain.Player, error) {
	args := m.Called(hash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*domain.Player), args.Error(1)
}

// GetByUsername mocks retrieving a player by username.
func (m *MockPlayerRepository) GetByUsername(username string) (*domain.Player, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*domain.Player), args.Error(1)
}

// UpdateLastActive mocks updating the player's last active timestamp.
func (m *MockPlayerRepository) UpdateLastActive(id uuid.UUID) error {
	args := m.Called(id)

	return args.Error(0)
}

// Deactivate mocks deactivating a player.
func (m *MockPlayerRepository) Deactivate(id uuid.UUID) error {
	args := m.Called(id)

	return args.Error(0)
}

// GetServerCount mocks getting the server count for a player.
func (m *MockPlayerRepository) GetServerCount(id uuid.UUID) (int64, error) {
	args := m.Called(id)

	return args.Get(0).(int64), args.Error(1)
}

// MockServerRepository is a mock implementation of domain.ServerRepository.
type MockServerRepository struct {
	mock.Mock
}

// NewMockServerRepository creates a new mock server repository.
func NewMockServerRepository() *MockServerRepository {
	return &MockServerRepository{}
}

// Create mocks creating a new server.
func (m *MockServerRepository) Create(server *domain.Server) error {
	args := m.Called(server)

	return args.Error(0)
}

// GetByIP mocks retrieving a server by IP.
func (m *MockServerRepository) GetByIP(ip netip.Addr) (*domain.Server, error) {
	args := m.Called(ip)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*domain.Server), args.Error(1)
}

// GetByOwner mocks retrieving servers by owner.
func (m *MockServerRepository) GetByOwner(ownerID uuid.UUID) ([]*domain.Server, error) {
	args := m.Called(ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*domain.Server), args.Error(1)
}

// GetUnowned mocks retrieving unowned servers.
func (m *MockServerRepository) GetUnowned(limit, offset int) ([]*domain.Server, error) {
	args := m.Called(limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*domain.Server), args.Error(1)
}

// GetAll mocks retrieving all servers.
func (m *MockServerRepository) GetAll(limit, offset int) ([]*domain.ServerWithOwner, error) {
	args := m.Called(limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*domain.ServerWithOwner), args.Error(1)
}

// CountByOwner mocks counting servers by owner.
func (m *MockServerRepository) CountByOwner(ownerID uuid.UUID) (int64, error) {
	args := m.Called(ownerID)

	return args.Get(0).(int64), args.Error(1)
}

// CountTotal mocks counting total servers.
func (m *MockServerRepository) CountTotal() (int64, error) {
	args := m.Called()

	return args.Get(0).(int64), args.Error(1)
}

// CountUnowned mocks counting unowned servers.
func (m *MockServerRepository) CountUnowned() (int64, error) {
	args := m.Called()

	return args.Get(0).(int64), args.Error(1)
}

// UpdateOwner mocks updating server owner.
func (m *MockServerRepository) UpdateOwner(ip netip.Addr, newOwnerID *uuid.UUID, cooldownUntil time.Time) error {
	args := m.Called(ip, newOwnerID, cooldownUntil)

	return args.Error(0)
}

// UpdateCooldown mocks updating server cooldown.
func (m *MockServerRepository) UpdateCooldown(ip netip.Addr, cooldownUntil time.Time) error {
	args := m.Called(ip, cooldownUntil)

	return args.Error(0)
}

// GetRandomUnowned mocks retrieving random unowned servers.
func (m *MockServerRepository) GetRandomUnowned(count int) ([]*domain.Server, error) {
	args := m.Called(count)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*domain.Server), args.Error(1)
}

// AssignToPlayer mocks assigning servers to a player.
func (m *MockServerRepository) AssignToPlayer(ips []netip.Addr, playerID uuid.UUID, capturedAt time.Time) error {
	args := m.Called(ips, playerID, capturedAt)

	return args.Error(0)
}

// MockEventRepository is a mock implementation of domain.EventRepository.
type MockEventRepository struct {
	mock.Mock
}

// NewMockEventRepository creates a new mock event repository.
func NewMockEventRepository() *MockEventRepository {
	return &MockEventRepository{}
}

// Append mocks appending an event.
func (m *MockEventRepository) Append(event *domain.GameEvent) error {
	args := m.Called(event)

	return args.Error(0)
}

// AppendInTx mocks appending an event within a transaction.
func (m *MockEventRepository) AppendInTx(tx any, event *domain.GameEvent) error {
	args := m.Called(tx, event)

	return args.Error(0)
}

// GetByAggregate mocks retrieving events by aggregate.
func (m *MockEventRepository) GetByAggregate(aggregateType domain.AggregateType, aggregateID string) ([]*domain.GameEvent, error) {
	args := m.Called(aggregateType, aggregateID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*domain.GameEvent), args.Error(1)
}

// GetByAggregateSince mocks retrieving events since a version.
func (m *MockEventRepository) GetByAggregateSince(aggregateType domain.AggregateType, aggregateID string, sinceVersion int) ([]*domain.GameEvent, error) {
	args := m.Called(aggregateType, aggregateID, sinceVersion)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*domain.GameEvent), args.Error(1)
}

// GetRecent mocks retrieving recent events.
func (m *MockEventRepository) GetRecent(limit int) ([]*domain.GameEvent, error) {
	args := m.Called(limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*domain.GameEvent), args.Error(1)
}

// GetByTimeRange mocks retrieving events within a time range.
func (m *MockEventRepository) GetByTimeRange(start, end time.Time, limit int) ([]*domain.GameEvent, error) {
	args := m.Called(start, end, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*domain.GameEvent), args.Error(1)
}

// MockSessionStore is a mock implementation of the session store.
type MockSessionStore struct {
	mock.Mock
}

// NewMockSessionStore creates a new mock session store.
func NewMockSessionStore() *MockSessionStore {
	return &MockSessionStore{}
}

// Create mocks creating a session.
func (m *MockSessionStore) Create(ctx context.Context, apiKeyHash string, session any) error {
	args := m.Called(ctx, apiKeyHash, session)

	return args.Error(0)
}

// Get mocks getting a session.
func (m *MockSessionStore) Get(ctx context.Context, apiKeyHash string) (any, error) {
	args := m.Called(ctx, apiKeyHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0), args.Error(1)
}

// Delete mocks deleting a session.
func (m *MockSessionStore) Delete(ctx context.Context, apiKeyHash string) error {
	args := m.Called(ctx, apiKeyHash)

	return args.Error(0)
}

// Refresh mocks refreshing a session.
func (m *MockSessionStore) Refresh(ctx context.Context, apiKeyHash string) error {
	args := m.Called(ctx, apiKeyHash)

	return args.Error(0)
}

// Exists mocks checking if a session exists.
func (m *MockSessionStore) Exists(ctx context.Context, apiKeyHash string) (bool, error) {
	args := m.Called(ctx, apiKeyHash)

	return args.Bool(0), args.Error(1)
}

// MockRegistrationLimiter is a mock implementation of the registration limiter.
type MockRegistrationLimiter struct {
	mock.Mock
}

// NewMockRegistrationLimiter creates a new mock registration limiter.
func NewMockRegistrationLimiter() *MockRegistrationLimiter {
	return &MockRegistrationLimiter{}
}

// GetRegistrationByIP mocks getting registration by IP.
func (m *MockRegistrationLimiter) GetRegistrationByIP(ctx context.Context, ip string) (string, error) {
	args := m.Called(ctx, ip)

	return args.String(0), args.Error(1)
}

// RecordRegistration mocks recording a registration.
func (m *MockRegistrationLimiter) RecordRegistration(ctx context.Context, ip string, playerID string) error {
	args := m.Called(ctx, ip, playerID)

	return args.Error(0)
}

// MockServerCache is a mock implementation of the server cache.
type MockServerCache struct {
	mock.Mock
}

// NewMockServerCache creates a new mock server cache.
func NewMockServerCache() *MockServerCache {
	return &MockServerCache{}
}

// GetOwner mocks getting server owner.
func (m *MockServerCache) GetOwner(ctx context.Context, ip netip.Addr) (*uuid.UUID, error) {
	args := m.Called(ctx, ip)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*uuid.UUID), args.Error(1)
}

// SetOwner mocks setting server owner.
func (m *MockServerCache) SetOwner(ctx context.Context, ip netip.Addr, ownerID *uuid.UUID) error {
	args := m.Called(ctx, ip, ownerID)

	return args.Error(0)
}

// RemoveOwner mocks removing server owner.
func (m *MockServerCache) RemoveOwner(ctx context.Context, ip netip.Addr) error {
	args := m.Called(ctx, ip)

	return args.Error(0)
}

// GetCooldown mocks getting server cooldown.
func (m *MockServerCache) GetCooldown(ctx context.Context, ip netip.Addr) (*time.Time, error) {
	args := m.Called(ctx, ip)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*time.Time), args.Error(1)
}

// SetCooldown mocks setting server cooldown.
func (m *MockServerCache) SetCooldown(ctx context.Context, ip netip.Addr, cooldownUntil time.Time, ttl time.Duration) error {
	args := m.Called(ctx, ip, cooldownUntil, ttl)

	return args.Error(0)
}

// IsOnCooldown mocks checking if server is on cooldown.
func (m *MockServerCache) IsOnCooldown(ctx context.Context, ip netip.Addr) (bool, error) {
	args := m.Called(ctx, ip)

	return args.Bool(0), args.Error(1)
}

// MockLeaderboardStore is a mock implementation of the leaderboard store.
type MockLeaderboardStore struct {
	mock.Mock
}

// NewMockLeaderboardStore creates a new mock leaderboard store.
func NewMockLeaderboardStore() *MockLeaderboardStore {
	return &MockLeaderboardStore{}
}

// UpdateScore mocks updating score.
func (m *MockLeaderboardStore) UpdateScore(ctx context.Context, playerID uuid.UUID, score int64) error {
	args := m.Called(ctx, playerID, score)

	return args.Error(0)
}

// IncrementScore mocks incrementing score.
func (m *MockLeaderboardStore) IncrementScore(ctx context.Context, playerID uuid.UUID, delta int64) error {
	args := m.Called(ctx, playerID, delta)

	return args.Error(0)
}

// GetScore mocks getting score.
func (m *MockLeaderboardStore) GetScore(ctx context.Context, playerID uuid.UUID) (int64, error) {
	args := m.Called(ctx, playerID)

	return args.Get(0).(int64), args.Error(1)
}

// GetRank mocks getting rank.
func (m *MockLeaderboardStore) GetRank(ctx context.Context, playerID uuid.UUID) (int64, error) {
	args := m.Called(ctx, playerID)

	return args.Get(0).(int64), args.Error(1)
}

// GetTopPlayers mocks getting top players.
func (m *MockLeaderboardStore) GetTopPlayers(ctx context.Context, limit int64) ([]any, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]any), args.Error(1)
}

// GetTotalPlayers mocks getting total players.
func (m *MockLeaderboardStore) GetTotalPlayers(ctx context.Context) (int64, error) {
	args := m.Called(ctx)

	return args.Get(0).(int64), args.Error(1)
}

// RemovePlayer mocks removing player.
func (m *MockLeaderboardStore) RemovePlayer(ctx context.Context, playerID uuid.UUID) error {
	args := m.Called(ctx, playerID)

	return args.Error(0)
}

// AtomicUpdateScore mocks atomic score update.
func (m *MockLeaderboardStore) AtomicUpdateScore(ctx context.Context, playerID uuid.UUID, delta int64) (int64, error) {
	args := m.Called(ctx, playerID, delta)

	return args.Get(0).(int64), args.Error(1)
}
