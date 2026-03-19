-- +goose Up

-- Server War Database Schema

-- Players table
CREATE TABLE players (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    api_key_hash VARCHAR(64) NOT NULL UNIQUE,
    username VARCHAR(50) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_active_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    protection_until TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT (NOW() + INTERVAL '1 hour'),
    is_active BOOLEAN DEFAULT true
);

CREATE INDEX idx_players_api_key ON players(api_key_hash);
CREATE INDEX idx_players_active ON players(is_active, last_active_at);
CREATE INDEX idx_players_username ON players(username);
CREATE INDEX idx_players_protection ON players(protection_until);

-- Servers table
-- Using INET type for IPv4 addresses
CREATE TABLE servers (
    ip INET PRIMARY KEY,
    owner_id UUID REFERENCES players(id) ON DELETE SET NULL,
    bandwidth INT NOT NULL DEFAULT 100,
    cpu_memory INT NOT NULL DEFAULT 100,
    captured_at TIMESTAMP WITH TIME ZONE,
    last_attack_at TIMESTAMP WITH TIME ZONE,
    cooldown_until TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX idx_servers_owner ON servers(owner_id);
CREATE INDEX idx_servers_cooldown ON servers(cooldown_until);
CREATE INDEX idx_servers_unowned ON servers(owner_id) WHERE owner_id IS NULL;
CREATE INDEX idx_servers_last_attack ON servers(last_attack_at);

-- Game events table (Event Sourcing)
CREATE TABLE game_events (
    id BIGSERIAL PRIMARY KEY,
    event_type VARCHAR(50) NOT NULL,
    aggregate_id VARCHAR(50) NOT NULL,
    aggregate_type VARCHAR(30) NOT NULL,
    payload JSONB NOT NULL,
    metadata JSONB,
    version INT NOT NULL DEFAULT 1,
    occurred_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_events_aggregate ON game_events(aggregate_type, aggregate_id, version);
CREATE INDEX idx_events_type ON game_events(event_type, occurred_at);
CREATE INDEX idx_events_time ON game_events(occurred_at DESC);

-- Function to update updated_at timestamp

-- +goose statementbegin
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';
-- +goose statementend

-- Trigger to auto-update updated_at on servers
CREATE TRIGGER update_servers_updated_at 
    BEFORE UPDATE ON servers 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- Comments for documentation
COMMENT ON TABLE players IS 'Game players with their authentication data';
COMMENT ON TABLE servers IS 'Virtual servers (IPv4 addresses) that can be captured';
COMMENT ON TABLE game_events IS 'Event store for game state replay capability';

COMMENT ON COLUMN players.protection_until IS 'Timestamp until which the player is protected from attacks (both attacking and being attacked)';

COMMENT ON COLUMN servers.ip IS 'IPv4 address of the virtual server';
COMMENT ON COLUMN servers.bandwidth IS 'Attack power of the server';
COMMENT ON COLUMN servers.cpu_memory IS 'Defense power of the server';
COMMENT ON COLUMN servers.cooldown_until IS 'Timestamp until which the server cannot be attacked';

-- +goose Down
DROP TRIGGER IF EXISTS update_servers_updated_at ON servers;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS game_events;
DROP TABLE IF EXISTS servers;
DROP TABLE IF EXISTS players;
