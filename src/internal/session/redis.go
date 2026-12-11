package session

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore stores sessions under session:{id} keys.
type RedisStore struct {
	client *redis.Client
}

// NewRedisStore creates a Redis-backed session store.
func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{client: client}
}

// Set stores a session mapping with a TTL.
func (s *RedisStore) Set(ctx context.Context, id string, userID int64, ttl time.Duration) error {
	return s.client.Set(ctx, "session:"+id, userID, ttl).Err()
}

// Get returns the user ID for a session, or ErrNotFound when it is absent.
func (s *RedisStore) Get(ctx context.Context, id string) (int64, error) {
	userID, err := s.client.Get(ctx, "session:"+id).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, ErrNotFound
	}
	return userID, err
}

// Delete removes a session key.
func (s *RedisStore) Delete(ctx context.Context, id string) error {
	return s.client.Del(ctx, "session:"+id).Err()
}
