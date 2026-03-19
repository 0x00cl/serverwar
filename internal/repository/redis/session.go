// Copyright (C) 2026 Tomás Gutiérrez L. (0x00cl)
// SPDX-License-Identifier: AGPL-3.0-only

package redis

import (
	"context"
	"serverwar/internal/gameerrors"
	"time"

	"github.com/bytedance/sonic"
	"github.com/google/uuid"
)

const (
	SessionKeyPrefix = "session:"
	SessionTTL       = 24 * time.Hour
)

// Session represents a player session.
type Session struct {
	PlayerID  uuid.UUID `json:"player_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

type SessionStore struct {
	client *Client
}

func NewSessionStore(client *Client) *SessionStore {
	return &SessionStore{client: client}
}

func (s *SessionStore) Create(ctx context.Context, apiKeyHash string, session *Session) error {
	key := SessionKeyPrefix + apiKeyHash

	data, err := sonic.Marshal(session)
	if err != nil {
		return gameerrors.Internal(err)
	}

	if err := s.client.Set(ctx, key, data, SessionTTL); err != nil {
		return gameerrors.Internal(err)
	}

	return nil
}

// Get a session by API key hash.
func (s *SessionStore) Get(ctx context.Context, apiKeyHash string) (*Session, error) {
	key := SessionKeyPrefix + apiKeyHash

	data, err := s.client.Get(ctx, key)
	if err != nil {
		return nil, gameerrors.Internal(err)
	}

	var session Session
	if err := sonic.Unmarshal([]byte(data), &session); err != nil {
		return nil, gameerrors.Internal(err)
	}

	return &session, nil
}

func (s *SessionStore) Delete(ctx context.Context, apiKeyHash string) error {
	key := SessionKeyPrefix + apiKeyHash

	return s.client.Del(ctx, key)
}

func (s *SessionStore) Exists(ctx context.Context, apiKeyHash string) (bool, error) {
	key := SessionKeyPrefix + apiKeyHash

	count, err := s.client.Exists(ctx, key)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
