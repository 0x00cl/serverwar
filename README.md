# Server War - Multiplayer Server Conquest Game

A multiplayer strategy game where players control virtual servers (IPv4 addresses). Players can attack opponents' servers, defend their own, and capture vulnerable servers. The game is played entirely via REST API calls.

## Play now!

Homepage of the hosted game: https://serverwar.0x00.cl

## Quick Start

### Manual Setup

1. **Prerequisites**
   - Go 1.25+
   - PostgreSQL 16+
   - Redis 8.6+

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Run migrations**
   Check makefile for postgres URL and modify it if needed then run:

   ```bash
   make migrate-up
   ```

4. **Start the server**
   ```bash
   make run
   ```

### Using Podman Compose

```bash
# Start all services
podman-compose up -d

# View logs
podman-compose logs -f api

# Stop services
podman-compose down
```

## Game Mechanics

### Server Properties

Each server has:
- **IP Address** - Unique identifier (IPv4)
- **Owner** - Player who controls it (or unowned)
- **Bandwidth** - Attack power (default: 100)
- **CPU/Memory** - Defense power (default: 100)

### Attack Resolution

An attack succeeds when:
```
attacker_bandwidth >= defender_cpu_memory
```

### Cooldowns

- After any attack attempt (success or failure), the server enters cooldown
- Default cooldown: 5 minutes
- Servers on cooldown cannot be attacked

### Win Condition

Capture all servers to win the game!

## Configuration

Environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | HTTP server port | `8080` |
| `DATABASE_URL` | PostgreSQL connection string | Required |
| `REDIS_URL` | Redis connection string | Required |
| `GAME_IP_RANGE` | IP range for servers | `10.0.0.0/16` |
| `GAME_INITIAL_SERVERS` | Starting servers per player | `3` |
| `GAME_SERVER_BANDWIDTH` | Default attack power | `100` |
| `GAME_SERVER_CPU_MEMORY` | Default defense power | `100` |
| `GAME_ATTACK_COOLDOWN` | Cooldown duration | `5m` |
| `GAME_PROTECTION_DURATION` | Player protection after a player has registered | `30m` |
| `GAME_CAPTURE_PROTECTION_DURATION` | Server protection after a player has captured a server | `2m` |
| `RATE_LIMIT_REQUESTS` | Requests per window | `100` |
| `RATE_LIMIT_WINDOW` | Rate limit window | `1m` |
| `SECURITY_BROWSER_BLOCKING_ENABLED` | Enable browser blocking | `true` |
| `SECURITY_REGISTRATION_LIMIT_PER_IP` | Maximum number of registrations per IP | `1` |
| `SECURITY_REGISTRATION_LIMIT_WINDOW` | Registration limit window | `4h` |
| `SECURITY_API_KEY_SECRET` | Secret for API key generation | Required |
| `SECURITY_BLOCKED_WORDS_FILE` | Path to blocked words file for usernames | `config/blocked_words.json` |
| `LOG_LEVEL` | Log level | `info` |

## Development

```bash
# Run tests
make test

# Run with coverage
make test-coverage

# Format code
make fmt

# Start development environment (Uses podman to start postgres and redis container)
make dev
```

## License

AGPL-3.0-or-later