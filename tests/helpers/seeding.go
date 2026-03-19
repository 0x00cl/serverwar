package helpers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"serverwar/internal/domain"
	"serverwar/internal/repository/postgres"
)

// SeedTestServers seeds the database with test servers.
func SeedTestServers(t *testing.T, ctx context.Context, serverRepo *postgres.ServerRepository, count int) {
	t.Helper()

	for i := range count {
		ip := netip.AddrFrom4([4]byte{10, 0, byte(i / 256), byte(i % 256)})
		server := domain.NewServer(ip, 100, 100)
		err := serverRepo.Create(ctx, server)
		require.NoError(t, err, "Failed to create test server")
	}
}

// RegisterTestPlayer registers a test player and returns the API key.
func RegisterTestPlayer(t *testing.T, app *fiber.App, username string) string {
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

// GetPlayerIDFromAPIKey gets the player ID from an API key.
func GetPlayerIDFromAPIKey(t *testing.T, app *fiber.App, apiKey string) uuid.UUID {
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
