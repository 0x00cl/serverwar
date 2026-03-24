// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3/log"
)

type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	Game      GameConfig
	RateLimit RateLimitConfig
	Security  SecurityConfig
	Log       LogConfig
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type DatabaseConfig struct {
	URL         string
	MaxConns    int32
	MinConns    int32
	MaxIdleTime time.Duration
}

type RedisConfig struct {
	URL        string
	MaxRetries int
}

type GameConfig struct {
	IPRange                   string
	InitialServers            int
	ServerBandwidth           int
	ServerCPUMemory           int
	AttackCooldown            time.Duration
	ProtectionDuration        time.Duration // Protection for new players
	CaptureProtectionDuration time.Duration // Protection after server is captured
}

type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

type LogConfig struct {
	Level                string
	RequestLoggerEnabled bool
}

type SecurityConfig struct {
	BrowserBlockingEnabled  bool
	RegistrationLimitPerIP  int
	RegistrationLimitWindow time.Duration
	APIKeySecret            string
	BlockedWordsFile        string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  getDurationEnv("SERVER_READ_TIMEOUT", 5*time.Second),
			WriteTimeout: getDurationEnv("SERVER_WRITE_TIMEOUT", 5*time.Second),
		},
		Database: DatabaseConfig{
			URL:         getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/serverwar?sslmode=disable"),
			MaxConns:    getInt32Env("DATABASE_MAX_CONNS", 100),
			MinConns:    getInt32Env("DATABASE_MIN_CONNS", 10),
			MaxIdleTime: getDurationEnv("DATABASE_MAX_IDLE_TIME", 5*time.Minute),
		},
		Redis: RedisConfig{
			URL:        getEnv("REDIS_URL", "redis://localhost:6379/0"),
			MaxRetries: getIntEnv("REDIS_MAX_RETRIES", 3),
		},
		Game: GameConfig{
			IPRange:                   getEnv("GAME_IP_RANGE", "10.0.0.0/16"),
			InitialServers:            getIntEnv("GAME_INITIAL_SERVERS", 3),
			ServerBandwidth:           getIntEnv("GAME_SERVER_BANDWIDTH", 100),
			ServerCPUMemory:           getIntEnv("GAME_SERVER_CPU_MEMORY", 100),
			AttackCooldown:            getDurationEnv("GAME_ATTACK_COOLDOWN", 1*time.Minute),
			ProtectionDuration:        getDurationEnv("GAME_PROTECTION_DURATION", 30*time.Minute),
			CaptureProtectionDuration: getDurationEnv("GAME_CAPTURE_PROTECTION_DURATION", 2*time.Minute),
		},
		RateLimit: RateLimitConfig{
			Requests: getIntEnv("RATE_LIMIT_REQUESTS", 240),
			Window:   getDurationEnv("RATE_LIMIT_WINDOW", 1*time.Minute),
		},
		Security: SecurityConfig{
			BrowserBlockingEnabled:  getBoolEnv("SECURITY_BROWSER_BLOCKING_ENABLED", true),
			RegistrationLimitPerIP:  getIntEnv("SECURITY_REGISTRATION_LIMIT_PER_IP", 1),
			RegistrationLimitWindow: getDurationEnv("SECURITY_REGISTRATION_LIMIT_WINDOW", 4*time.Hour),
			APIKeySecret:            getEnv("SECURITY_API_KEY_SECRET", ""),
			BlockedWordsFile:        getEnv("SECURITY_BLOCKED_WORDS_FILE", "config/blocked_words.json"),
		},
		Log: LogConfig{
			Level:                getEnv("LOG_LEVEL", "info"),
			RequestLoggerEnabled: getBoolEnv("REQUEST_LOGGER_ENABLED", true),
		},
	}

	err := cfg.Validate()
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Database.URL == "" {
		return errors.New("DATABASE_URL is required")
	}

	if c.Redis.URL == "" {
		return errors.New("REDIS_URL is required")
	}

	if c.Game.InitialServers < 1 {
		return errors.New("GAME_INITIAL_SERVERS must be at least 1")
	}

	if c.Game.ServerBandwidth < 1 {
		return errors.New("GAME_SERVER_BANDWIDTH must be at least 1")
	}

	if c.Game.ServerCPUMemory < 1 {
		return errors.New("GAME_SERVER_CPU_MEMORY must be at least 1")
	}

	if c.Security.APIKeySecret == "" {
		return errors.New("SECURITY_API_KEY_SECRET must be set to a secure value (default is not allowed)")
	}

	return nil
}

func (c *Config) ParseLogLevel() log.Level {
	switch strings.ToLower(c.Log.Level) {
	case "debug":
		return log.LevelDebug
	case "info":
		return log.LevelInfo
	case "warn", "warning":
		return log.LevelWarn
	case "error":
		return log.LevelError
	case "fatal":
		return log.LevelFatal
	case "panic":
		return log.LevelPanic
	default:
		return log.LevelInfo
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}

	return defaultValue
}

func getInt32Env(key string, defaultValue int32) int32 {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.ParseInt(value, 10, 32); err == nil {
			return int32(i)
		}
	}

	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
	}

	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return strings.ToLower(value) == "true" || value == "1"
	}

	return defaultValue
}

// BlockedWordsConfig represents the structure of the blocked words JSON file.
type BlockedWordsConfig struct {
	BlockedUsernames []string `json:"blocked_usernames"`
	BlockedWords     []string `json:"blocked_words"`
}

// LoadBlockedWords loads blocked usernames and words from a JSON file.
func LoadBlockedWords(filePath string) ([]string, []string, error) {
	// If file doesn't exist, return empty lists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return []string{}, []string{}, nil
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read blocked words file: %w", err)
	}

	var config BlockedWordsConfig
	if err := sonic.Unmarshal(data, &config); err != nil {
		return nil, nil, fmt.Errorf("failed to parse blocked words file: %w", err)
	}

	return config.BlockedUsernames, config.BlockedWords, nil
}
