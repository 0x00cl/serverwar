package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bytedance/sonic"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"serverwar/internal/config"
	"serverwar/internal/gameerrors"
	"serverwar/internal/handler"
	"serverwar/internal/repository/postgres"
	"serverwar/internal/repository/redis"
	"serverwar/internal/service"
	testcontainers "serverwar/tests/testcontainers"
)

// TestLeaderboardAPI tests the leaderboard API endpoints.
func TestLeaderboardAPI(t *testing.T) {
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

	t.Run("Get leaderboard", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		// Register multiple players
		_ = registerTestPlayer(t, app, "leader1")
		_ = registerTestPlayer(t, app, "leader2")
		_ = registerTestPlayer(t, app, "leader3")

		req := httptest.NewRequest(http.MethodGet, "/v1/game/leaderboard", nil)

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		var result map[string]any

		err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Contains(t, result, "entries")
		assert.Contains(t, result, "total")
		assert.Contains(t, result, "page")
		assert.Contains(t, result, "per_page")
	})

	t.Run("Get leaderboard with pagination", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		// Need enough servers for 5 players (3 servers each = 15 minimum)
		seedTestServers(t, ctx, serverRepo, 20)

		// Register multiple players
		for i := range 5 {
			_ = registerTestPlayer(t, app, "paginated"+string(rune('0'+i)))
		}

		req := httptest.NewRequest(http.MethodGet, "/v1/game/leaderboard?page=1&per_page=3", nil)

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		var result map[string]any

		err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		entries := result["entries"].([]any)
		assert.LessOrEqual(t, len(entries), 3, "Should return at most 3 entries")
	})

	t.Run("Get my ranking", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		apiKey := registerTestPlayer(t, app, "rankuser")

		req := httptest.NewRequest(http.MethodGet, "/v1/players/me/ranking", nil)
		req.Header.Set("Authorization", "Bearer "+apiKey)

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		var result map[string]any

		err = sonic.ConfigDefault.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Contains(t, result, "rank")
		assert.Contains(t, result, "server_count")
	})

	t.Run("Get my ranking without auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/players/me/ranking", nil)

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("Leaderboard is public", func(t *testing.T) {
		containers.CleanupTables(ctx, t)
		containers.CleanupRedis(ctx, t)
		seedTestServers(t, ctx, serverRepo, 10)

		// Register a player (no auth needed for leaderboard)
		_ = registerTestPlayer(t, app, "publicuser")

		// Access leaderboard without auth
		req := httptest.NewRequest(http.MethodGet, "/v1/game/leaderboard", nil)

		resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
		require.NoError(t, err)

		defer resp.Body.Close()

		// Leaderboard should be accessible without auth
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	})
}
