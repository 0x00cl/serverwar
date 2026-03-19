package integration

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"github.com/bytedance/sonic"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"serverwar/internal/config"
	"serverwar/internal/domain"
	"serverwar/internal/gameerrors"
	"serverwar/internal/handler"
	"serverwar/internal/repository/postgres"
	"serverwar/internal/repository/redis"
	"serverwar/internal/service"
	testcontainers "serverwar/tests/testcontainers"
)

// TestPlayerAPI tests the player API endpoints.
func TestPlayerAPI(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup test containers
	containers, err := testcontainers.SetupTestContainers(ctx, t)

	require.NoError(t, err, "Failed to setup test containers")
	defer containers.Terminate(ctx, t)

	// Create repositories
	playerRepo := postgres.NewPlayerRepository(containers.DB.Pool)
	serverRepo := postgres.NewServerRepository(containers.DB.Pool)
	eventRepo := postgres.NewEventRepository(containers.DB.Pool)

	// Create Redis stores
	sessionStore := redis.NewSessionStore(containers.RedisClient)
	// Note: registrationLimiter is set to nil to disable IP-based rate limiting in tests
	// This allows multiple registrations from the same IP during testing
	leaderboardStore := redis.NewLeaderboardStore(containers.RedisClient)
	serverCache := redis.NewServerCache(containers.RedisClient)

	// Create test config
	cfg := config.GameConfig{
		InitialServers:     3,
		ProtectionDuration: time.Hour,
		AttackCooldown:     5 * time.Minute,
	}

	// Create services
	securityCfg := config.SecurityConfig{
		BrowserBlockingEnabled:  true,
		RegistrationLimitPerIP:  1,
		RegistrationLimitWindow: 4 * time.Hour,
		APIKeySecret:            "test-secret",
		BlockedWordsFile:        "config/blocked_words.json",
	}

	playerService, err := service.NewPlayerService(containers.DB, playerRepo, serverRepo, eventRepo, sessionStore, nil, leaderboardStore, cfg, securityCfg)
	if err != nil {
		t.Fatalf("Failed to create player service: %v", err)
	}

	gameService := service.NewGameService(containers.DB, serverRepo, playerRepo, eventRepo, serverCache, leaderboardStore, cfg)
	serverService := service.NewServerService(serverRepo, playerRepo)
	leaderboardService := service.NewLeaderboardService(leaderboardStore, playerRepo, serverRepo)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:         "Server War Test API",
		ErrorHandler:    gameerrors.HttpErrorHandler,
		StructValidator: &handler.StructValidator{ValidateInst: validator.New(validator.WithRequiredStructEnabled())},
	})

	// Register routes
	playerHandler := handler.NewPlayerHandler(playerService)
	playerHandler.RegisterRoutes(app, securityCfg.APIKeySecret)

	gameHandler := handler.NewGameHandler(gameService)
	gameHandler.RegisterRoutes(app, playerService, securityCfg.APIKeySecret)

	serverHandler := handler.NewServerHandler(serverService)
	serverHandler.RegisterRoutes(app, playerService, securityCfg.APIKeySecret)

	leaderboardHandler := handler.NewLeaderboardHandler(leaderboardService)
	leaderboardHandler.RegisterRoutes(app, playerService, securityCfg.APIKeySecret)

	t.Run("Register new player", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		body := map[string]string{"username": "testplayer"}
		jsonBody, _ := sonic.Marshal(body)

		req := httptest.NewRequest(http.MethodPost, "/v1/players/register", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Api-Client", "test")

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusCreated, resp.StatusCode)

		var result map[string]any

		err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.NotEmpty(t, result["player_id"])
		assert.Equal(t, "testplayer", result["username"])
		assert.NotEmpty(t, result["api_key"])
		assert.NotEmpty(t, result["initial_servers"])
		assert.Len(t, result["initial_servers"], 3)
	})

	t.Run("Register with duplicate username", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		// Register first player
		body := map[string]string{"username": "duplicateuser"}
		jsonBody, _ := sonic.Marshal(body)

		req := httptest.NewRequest(http.MethodPost, "/v1/players/register", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Api-Client", "test")

		resp, _ := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		resp.Body.Close()

		// Try to register with same username
		req2 := httptest.NewRequest(http.MethodPost, "/v1/players/register", bytes.NewReader(jsonBody))
		req2.Header.Set("Content-Type", "application/json")
		req2.Header.Set("X-Api-Client", "test")

		resp2, err := app.Test(req2, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp2.Body.Close()

		assert.Equal(t, fiber.StatusConflict, resp2.StatusCode)
	})

	t.Run("Register with invalid username", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)

		body := map[string]string{"username": "ab"} // Too short
		jsonBody, _ := sonic.Marshal(body)

		req := httptest.NewRequest(http.MethodPost, "/v1/players/register", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Api-Client", "test")

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Register with blocked username", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)

		body := map[string]string{"username": "nigger"}
		jsonBody, _ := sonic.Marshal(body)

		req := httptest.NewRequest(http.MethodPost, "/v1/players/register", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Api-Client", "test")

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Register with blocked username 2", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)

		body := map[string]string{"username": "test_shitplay"}
		jsonBody, _ := sonic.Marshal(body)

		req := httptest.NewRequest(http.MethodPost, "/v1/players/register", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Api-Client", "test")

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Get current player", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		// Register a player first
		apiKey := registerTestPlayer(t, app, "getmeplayer")

		req := httptest.NewRequest(http.MethodGet, "/v1/players/me", nil)
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("X-Api-Client", "test")

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		var result map[string]any

		err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, "getmeplayer", result["username"])
		assert.NotEmpty(t, result["id"])
	})

	t.Run("Get current player without auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/players/me", nil)

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("Get current player with invalid API key", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/players/me", nil)
		req.Header.Set("Authorization", "Bearer invalid_api_key")

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("Deactivate account", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		// Register a player first
		apiKey := registerTestPlayer(t, app, "deactivateplayer")

		req := httptest.NewRequest(http.MethodDelete, "/v1/players/me", nil)
		req.Header.Set("Authorization", "Bearer "+apiKey)

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		// Verify player is deactivated
		req2 := httptest.NewRequest(http.MethodGet, "/v1/players/me", nil)
		req2.Header.Set("Authorization", "Bearer "+apiKey)

		resp2, err := app.Test(req2, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp2.Body.Close()

		assert.Equal(t, fiber.StatusForbidden, resp2.StatusCode)
	})
}

// Helper function to seed test servers.
func seedTestServers(t *testing.T, ctx context.Context, serverRepo *postgres.ServerRepository, count int) {
	t.Helper()

	for i := range count {
		ip := netip.AddrFrom4([4]byte{10, 0, byte(i / 256), byte(i % 256)})
		server := domain.NewServer(ip, 100, 100)
		err := serverRepo.Create(ctx, server)
		require.NoError(t, err, "Failed to create test server")
	}
}

// Helper function to register a test player and return the API key.
func registerTestPlayer(t *testing.T, app *fiber.App, username string) string {
	t.Helper()

	body := map[string]string{"username": username}
	jsonBody, _ := sonic.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/v1/players/register", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Client", "test")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	require.NoError(t, err, "Failed to register test player")

	defer resp.Body.Close()
	require.Equal(t, fiber.StatusCreated, resp.StatusCode, "Player registration failed")

	var result map[string]any

	err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err, "Failed to decode registration response")

	apiKey, ok := result["api_key"].(string)
	require.True(t, ok, "API key not found in response")
	require.NotEmpty(t, apiKey, "API key is empty")
	return apiKey
}

// Helper function to get player ID from API key.
func getPlayerIDFromAPIKey(t *testing.T, app *fiber.App, apiKey string) uuid.UUID {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/v1/players/me", nil)
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	require.NoError(t, err, "Failed to get player info")

	defer resp.Body.Close()

	require.Equal(t, fiber.StatusOK, resp.StatusCode, "Get player info failed")

	var result map[string]any

	err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err, "Failed to decode player response")

	playerIDStr, ok := result["id"].(string)
	require.True(t, ok, "Player ID not found in response")

	playerID, err := uuid.Parse(playerIDStr)
	require.NoError(t, err, "Failed to parse player ID")

	return playerID
}

// Unused but kept for reference - Fiber v3 uses adaptor for http.Handler.
var _ = adaptor.HTTPHandler
