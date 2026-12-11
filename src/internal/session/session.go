// Package session manages server-side sessions, Redis storage, session IDs,
// and the session cookie.
package session

import (
	"context"
	"time"
)

// Store defines the session persistence operations.
type Store interface {
	Set(ctx context.Context, id string, userID int64, ttl time.Duration) error
	Get(ctx context.Context, id string) (int64, error)
	Delete(ctx context.Context, id string) error
}

// Manager creates, resolves, and revokes sessions.
type Manager struct {
	store Store
	ttl   time.Duration
}

// NewManager creates a session manager with the given store and lifetime.
func NewManager(store Store, ttl time.Duration) *Manager {
	return &Manager{
		store: store,
		ttl:   ttl,
	}
}

// Create generates a session ID and stores the user ID until the TTL expires.
func (m *Manager) Create(ctx context.Context, userID int64) (string, error) {
	id, err := NewID()
	if err != nil {
		return "", err
	}
	if err := m.store.Set(ctx, id, userID, m.ttl); err != nil {
		return "", err
	}
	return id, nil
}

// Get resolves a session ID to its user ID.
func (m *Manager) Get(ctx context.Context, id string) (int64, error) {
	return m.store.Get(ctx, id)
}

// Delete revokes a session.
func (m *Manager) Delete(ctx context.Context, id string) error {
	return m.store.Delete(ctx, id)
}
