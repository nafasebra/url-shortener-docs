// Package ratelimit implements Redis-backed per-user and per-identity limits.
package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	createURLWindow = 15 * time.Second
	authWindow      = time.Minute
)

// Limiter stores rate-limit windows in Redis.
type Limiter struct {
	client *redis.Client
}

// NewLimiter creates a limiter backed by client.
func NewLimiter(client *redis.Client) *Limiter {
	return &Limiter{client: client}
}

// Allow atomically claims key for window using SET NX EX.
func (l *Limiter) Allow(ctx context.Context, key string, window time.Duration) (bool, error) {
	allowed, err := l.client.SetNX(ctx, key, 1, window).Result()
	if err != nil {
		return false, err
	}
	return allowed, nil
}

// AllowCreateURL applies the 15-second limit for one authenticated user.
func (l *Limiter) AllowCreateURL(ctx context.Context, userID int64) (bool, error) {
	return l.Allow(ctx, fmt.Sprintf("rate_limit:create_url:%d", userID), createURLWindow)
}

// AllowAuth applies the authentication endpoint limit for the given identity.
func (l *Limiter) AllowAuth(ctx context.Context, key string) (bool, error) {
	return l.Allow(ctx, fmt.Sprintf("rate_limit:auth:%s", key), authWindow)
}
