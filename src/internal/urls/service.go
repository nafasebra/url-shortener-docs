package urls

import "context"

type RateLimiter interface {
	AllowCreateURL(ctx context.Context, userID int64) (bool, error)
}

type Service struct {
	repo        Repository
	rateLimiter RateLimiter
}

func NewService(repo Repository, rateLimiter RateLimiter) *Service {
	return &Service{
		repo:        repo,
		rateLimiter: rateLimiter,
	}
}
