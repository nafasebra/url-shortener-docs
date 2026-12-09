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

type Limiter struct {
	client *redis.Client
}

func NewLimiter(client *redis.Client) *Limiter {
	return &Limiter{client: client}
}

func (l *Limiter) Allow(ctx context.Context, key string, window time.Duration) (bool, error) {
	allowed, err := l.client.SetNX(ctx, key, 1, window).Result()
	if err != nil {
		return false, err
	}
	return allowed, nil
}

func (l *Limiter) AllowCreateURL(ctx context.Context, userID int64) (bool, error) {
	return l.Allow(ctx, fmt.Sprintf("rate_limit:create_url:%d", userID), createURLWindow)
}

func (l *Limiter) AllowAuth(ctx context.Context, key string) (bool, error) {
	return l.Allow(ctx, fmt.Sprintf("rate_limit:auth:%s", key), authWindow)
}
