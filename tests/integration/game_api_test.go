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

// TestGameAPI tests the game action API endpoints.
func TestGameAPI(t *testing.T) {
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
	leaderboardStore := redis.NewLeaderboardStore(containers.RedisClient)
	serverCache := redis.NewServerCache(containers.RedisClient)

	// Create test config
	cfg := config.GameConfig{
		InitialServers:     3,
		ProtectionDuration: 0, // No protection in tests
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

	t.Run("Attack unowned server successfully", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)

		// Seed test servers for player registration (needs at least 3 for initial assignment)
		// Use IPs in 10.0.1.x range to avoid conflict with target server
		for i := range 10 {
			ip := netip.AddrFrom4([4]byte{10, 0, 1, byte(i)})
			server := domain.NewServer(ip, 100, 100)
			err := serverRepo.Create(ctx, server)
			require.NoError(t, err)
		}

		// Create additional unowned server for attack target
		// Using 10.0.0.100 which is outside the seeded range (10.0.1.0-10.0.1.9)
		ip := netip.AddrFrom4([4]byte{10, 0, 0, 100})
		server := domain.NewServer(ip, 100, 50)           // Low defense
		server.CooldownUntil = time.Now().Add(-time.Hour) // Not on cooldown
		timeAttack := time.Now().Add(-time.Hour)
		server.LastAttackAt = &timeAttack
		err := serverRepo.Create(ctx, server)
		require.NoError(t, err)

		// Register player
		apiKey := registerTestPlayer(t, app, "attacker1")

		// Get player's server for attacking
		playerID := getPlayerIDFromAPIKey(t, app, apiKey)
		servers, err := serverRepo.GetByOwner(ctx, playerID)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(servers), 1, "Player should have at least one server")

		attackReq := map[string]string{
			"attacking_ip": servers[0].IP.String(),
		}
		jsonBody, _ := sonic.Marshal(attackReq)

		req := httptest.NewRequest(http.MethodPost, "/v1/servers/10.0.0.100/attack", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("X-Api-Client", "my-client")

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		t.Logf("Response Status: %d", resp.StatusCode)

		var result map[string]any

		err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
		t.Logf("Decode error: %v, result: %+v", err, result)

		// Check that the response is successful (200)
		require.Equal(t, fiber.StatusOK, resp.StatusCode, "Attack should return 200 OK, got: %+v", result)

		// Attack should succeed (unowned server with low defense)
		success, ok := result["success"].(bool)
		require.True(t, ok, "Response should have 'success' field as boolean")
		assert.True(t, success, "Attack should succeed: %v", result)
	})

	t.Run("Attack with invalid target IP", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		apiKey := registerTestPlayer(t, app, "attacker2")

		attackReq := map[string]string{
			"attacking_ip": "10.0.0.1",
		}
		jsonBody, _ := sonic.Marshal(attackReq)

		req := httptest.NewRequest(http.MethodPost, "/v1/servers/invalid-ip/attack", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("X-Api-Client", "my-client")
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Attack with missing attacking IP", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		apiKey := registerTestPlayer(t, app, "attacker3")

		attackReq := map[string]string{}
		jsonBody, _ := sonic.Marshal(attackReq)

		req := httptest.NewRequest(http.MethodPost, "/v1/servers/10.0.0.1/attack", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Attack without auth", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)

		attackReq := map[string]string{
			"attacking_ip": "10.0.0.2",
		}
		jsonBody, _ := sonic.Marshal(attackReq)

		req := httptest.NewRequest(http.MethodPost, "/v1/servers/10.0.0.1/attack", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Api-Client", "my-client")
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("Scout server successfully", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)

		// Seed test servers for player registration
		seedTestServers(t, ctx, serverRepo, 10)

		// Create additional server to scout
		ip := netip.AddrFrom4([4]byte{10, 0, 0, 200})
		server := domain.NewServer(ip, 150, 200)
		err := serverRepo.Create(ctx, server)
		require.NoError(t, err)

		apiKey := registerTestPlayer(t, app, "scout1")

		scoutReq := map[string]string{}
		jsonBody, _ := sonic.Marshal(scoutReq)

		req := httptest.NewRequest(http.MethodPost, "/v1/servers/10.0.0.200/scout", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("X-Api-Client", "my-client")
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		var result map[string]any

		err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, "10.0.0.200", result["ip"])
	})

	t.Run("Scout with invalid target IP", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)

		// Seed test servers for player registration
		seedTestServers(t, ctx, serverRepo, 10)

		apiKey := registerTestPlayer(t, app, "scout2")

		req := httptest.NewRequest(http.MethodPost, "/v1/servers/invalid-ip/scout", bytes.NewReader([]byte("{}")))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("X-Api-Client", "my-client")
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Get game status", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		apiKey := registerTestPlayer(t, app, "statususer")

		req := httptest.NewRequest(http.MethodGet, "/v1/game/status", nil)
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("X-Api-Client", "my-client")
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		var result map[string]any

		err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Contains(t, result, "total_servers")
		assert.Contains(t, result, "total_players")
	})
}
