package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"reflect"
	"strings"
	"syscall"
	"time"

	"github.com/bytedance/sonic"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/jackc/pgx/v5"

	"serverwar/internal/config"
	"serverwar/internal/gameerrors"
	"serverwar/internal/handler"
	"serverwar/internal/handler/middleware"
	"serverwar/internal/repository/postgres"
	"serverwar/internal/repository/redis"
	"serverwar/internal/service"
)

// @title Docs - Server War
// @version 0.1.0
// @description A multiplayer strategy game where players control virtual servers (IPv4 addresses). Players can attack opponents servers, defend their own, and capture vulnerable servers. The game is played entirely via REST API calls.

// @contact.name Repository
// @contact.url https://github.com/0x00cl/serverwar

// @license.name AGPL-3.0-only
// @license.url https://www.gnu.org/licenses/agpl-3.0.html

// @host api.serverwar.0x00.cl
// @BasePath /
// @schemes https
// @query.collection.format multi
// @accept json
// @produce json

// @x-logo {"url": "/assets/serverwar-icon.png", "altText": "Server War logo"}

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and your API key.

func main() {
	// --- SETUP
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.SetLevel(cfg.ParseLogLevel())

	db, err := postgres.New(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.Migrate("migrations"); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Info("Database migrations completed")

	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()
	log.Info("Connected to Redis")

	// --- Repositories

	playerRepo := postgres.NewPlayerRepository(db.Pool)
	serverRepo := postgres.NewServerRepository(db.Pool)
	eventRepo := postgres.NewEventRepository(db.Pool)

	sessionStore := redis.NewSessionStore(redisClient)
	serverCache := redis.NewServerCache(redisClient)
	leaderboardStore := redis.NewLeaderboardStore(redisClient)

	registrationLimiter := redis.NewRegistrationLimiter(redisClient.GetClient(), cfg.Security.RegistrationLimitWindow, cfg.Security.RegistrationLimitPerIP)

	playerService, err := service.NewPlayerService(db, playerRepo, serverRepo, eventRepo, sessionStore, registrationLimiter, leaderboardStore, cfg.Game, cfg.Security)
	if err != nil {
		log.Fatalf("Failed to create player service: %v", err)
	}
	gameService := service.NewGameService(db, serverRepo, playerRepo, eventRepo, serverCache, leaderboardStore, cfg.Game)
	serverService := service.NewServerService(serverRepo, playerRepo)
	leaderboardService := service.NewLeaderboardService(leaderboardStore, playerRepo, serverRepo)

	playerHandler := handler.NewPlayerHandler(playerService)
	serverHandler := handler.NewServerHandler(serverService)
	gameHandler := handler.NewGameHandler(gameService)
	leaderboardHandler := handler.NewLeaderboardHandler(leaderboardService)

	val := validator.New(validator.WithRequiredStructEnabled())
	val.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	app := fiber.New(fiber.Config{
		AppName:      "Server War API v0.1.0",
		ServerHeader: "Server-War",
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		JSONEncoder:  sonic.Marshal,
		JSONDecoder:  sonic.Unmarshal,
		BodyLimit:    20 * 1024,
		ErrorHandler: gameerrors.HttpErrorHandler,
		TrustProxy:   true,
		ProxyHeader:  fiber.HeaderXForwardedFor,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Private: true,
		},
		StructValidator: &handler.StructValidator{ValidateInst: val},
	})

	app.Use(recoverer.New())
	if cfg.Log.RequestLoggerEnabled {
		app.Use(logger.New(logger.Config{
			TimeFormat: time.RFC3339,
		}))
	}
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.RateLimit.Requests,
		Expiration: cfg.RateLimit.Window,
		Storage:    middleware.NewRateLimitStore(cfg.Redis.URL),

		KeyGenerator: func(c fiber.Ctx) string {
			authHeader := c.Get("Authorization")

			if authHeader != "" {
				parts := strings.Split(authHeader, " ")
				if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
					return "apikey:" + parts[1]
				}
			}

			return "ip:" + c.IP()
		},
	}))

	// Browser blocking middleware
	if cfg.Security.BrowserBlockingEnabled {
		app.Use(middleware.BrowserBlockMiddleware())
	}

	app.Get("/v1/health", func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()

		health := fiber.Map{
			"status":    "healthy",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"services":  fiber.Map{},
		}

		dbStatus := "up"
		if err := db.Ping(ctx); err != nil {
			dbStatus = "down"
			health["status"] = "unhealthy"
		}
		health["services"].(fiber.Map)["database"] = fiber.Map{
			"status": dbStatus,
		}

		redisStatus := "up"
		if err := redisClient.Ping(ctx); err != nil {
			redisStatus = "down"
			health["status"] = "unhealthy"
		}
		health["services"].(fiber.Map)["redis"] = fiber.Map{
			"status": redisStatus,
		}

		return c.JSON(health)
	})

	app.Get("/v1", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":    "Server War API",
			"version": "0.1.0",
		})
	})

	playerHandler.RegisterRoutes(app, cfg.Security.APIKeySecret)
	serverHandler.RegisterRoutes(app, playerService, cfg.Security.APIKeySecret)
	gameHandler.RegisterRoutes(app, playerService, cfg.Security.APIKeySecret)
	leaderboardHandler.RegisterRoutes(app, playerService, cfg.Security.APIKeySecret)

	seedCtx, seedCancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer seedCancel()

	if err := seedServersIfNeeded(seedCtx, db, cfg.Game); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Fatalf("Server seeding timed out: %v", err)
		}
		log.Warnf("Failed to seed servers: %v", err)
	}

	// Rebuild leaderboard from database to ensure consistency
	rebuildCtx, rebuildCancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer rebuildCancel()

	if err := leaderboardService.RebuildLeaderboard(rebuildCtx); err != nil {
		log.Warnf("Failed to rebuild leaderboard: %v", err)
	} else {
		log.Info("Leaderboard rebuilt successfully")
	}

	go func() {
		addr := ":" + cfg.Server.Port
		if err := app.Listen(addr); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Infof("Server started on port %s", cfg.Server.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Errorf("Failed to shutdown server: %v", err)
	}

	log.Info("Server stopped")
}

// seedServersIfNeeded seeds the database with all IPs in the configured CIDR range
func seedServersIfNeeded(ctx context.Context, db *postgres.DB, cfg config.GameConfig) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	var count int
	err := db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM servers").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to count servers: %w", err)
	}

	if count > 0 {
		log.Infof("Database already has %d servers", count)
		return nil
	}

	_, ipnet, err := net.ParseCIDR(cfg.IPRange)
	if err != nil {
		return fmt.Errorf("invalid IP range %s: %w", cfg.IPRange, err)
	}

	ones, bits := ipnet.Mask.Size()
	totalIPs := 1 << (bits - ones)
	log.Infof("Seeding %d servers from IP range %s...", totalIPs, cfg.IPRange)

	batchSize := 10000
	inserted := 0

	batch := &pgx.Batch{}

	ip := netip.MustParseAddr(ipnet.IP.String())

	for i := range totalIPs {
		if i%batchSize == 0 {
			if err := ctx.Err(); err != nil {
				log.Warnf("Seeding cancelled after %d servers: %v", inserted, err)
				return err
			}
		}

		batch.Queue(
			"INSERT INTO servers (ip, bandwidth, cpu_memory) VALUES ($1, $2, $3)",
			ip.String(), cfg.ServerBandwidth, cfg.ServerCPUMemory,
		)

		// Send batch when full
		if batch.Len() >= batchSize {
			results := db.Pool.SendBatch(ctx, batch)
			for j := 0; j < batch.Len(); j++ {
				_, err := results.Exec()
				if err != nil {
					log.Warnf("Failed to insert server: %v", err)
				} else {
					inserted++
				}
			}
			results.Close()

			if inserted%100000 == 0 {
				log.Infof("Seeded %d/%d servers (%.1f%%)", inserted, totalIPs, float64(inserted)/float64(totalIPs)*100)
			}

			batch = &pgx.Batch{}
		}

		ip = ip.Next()
	}

	// Send remaining batch
	if batch.Len() > 0 {
		results := db.Pool.SendBatch(ctx, batch)
		for j := 0; j < batch.Len(); j++ {
			_, err := results.Exec()
			if err != nil {
				log.Warnf("Failed to insert server: %v", err)
			} else {
				inserted++
			}
		}
		results.Close()
	}

	log.Infof("Successfully seeded %d servers from %s", inserted, cfg.IPRange)
	return nil
}
