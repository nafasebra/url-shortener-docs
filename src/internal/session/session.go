package session

import (
	"context"
	"time"
)

type Store interface {
	Set(ctx context.Context, id string, userID int64, ttl time.Duration) error
	Get(ctx context.Context, id string) (int64, error)
	Delete(ctx context.Context, id string) error
}

type Manager struct {
	store Store
	ttl   time.Duration
}

func NewManager(store Store, ttl time.Duration) *Manager {
	return &Manager{
		store: store,
		ttl:   ttl,
	}
}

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

func (m *Manager) Get(ctx context.Context, id string) (int64, error) {
	return m.store.Get(ctx, id)
}

func (m *Manager) Delete(ctx context.Context, id string) error {
	return m.store.Delete(ctx, id)
}
