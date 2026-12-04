package auth

import "context"

type SessionStore interface {
	Create(ctx context.Context, userID int64) (string, error)
	Delete(ctx context.Context, sessionID string) error
}

type Service struct {
	users      Repository
	sessions   SessionStore
	bcryptCost int
}

func NewService(users Repository, sessions SessionStore, bcryptCost int) *Service {
	return &Service{
		users:      users,
		sessions:   sessions,
		bcryptCost: bcryptCost,
	}
}
