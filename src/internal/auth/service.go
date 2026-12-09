package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"url-shortener/internal/session"
)

const (
	maxEmailLength    = 255
	minPasswordLength = 8
	maxPasswordLength = 72
)

type SessionStore interface {
	Create(ctx context.Context, userID int64) (string, error)
	Get(ctx context.Context, sessionID string) (int64, error)
	Delete(ctx context.Context, sessionID string) error
}

type RateLimiter interface {
	AllowAuth(ctx context.Context, key string) (bool, error)
}

type Service struct {
	users       Repository
	sessions    SessionStore
	bcryptCost  int
	rateLimiter RateLimiter
}

func NewService(users Repository, sessions SessionStore, bcryptCost int, rateLimiters ...RateLimiter) *Service {
	var rateLimiter RateLimiter
	if len(rateLimiters) > 0 {
		rateLimiter = rateLimiters[0]
	}
	return &Service{
		users:       users,
		sessions:    sessions,
		bcryptCost:  bcryptCost,
		rateLimiter: rateLimiter,
	}
}

func (s *Service) Register(ctx context.Context, email, password string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !validEmail(email) {
		return User{}, ErrInvalidEmail
	}
	if !validPassword(password) {
		return User{}, ErrInvalidPassword
	}

	hash, err := HashPassword(password, s.bcryptCost)
	if err != nil {
		return User{}, err
	}

	return s.users.CreateUser(ctx, email, hash)
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !validEmail(email) {
		return "", ErrInvalidCredentials
	}

	if s.rateLimiter != nil {
		allowed, err := s.rateLimiter.AllowAuth(ctx, email)
		if err != nil {
			return "", err
		}
		if !allowed {
			return "", ErrRateLimited
		}
	}

	user, err := s.users.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if !CheckPassword(user.PasswordHash, password) {
		return "", ErrInvalidCredentials
	}

	return s.sessions.Create(ctx, user.ID)
}

func (s *Service) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return ErrUnauthenticated
	}

	if _, err := s.sessions.Get(ctx, sessionID); err != nil {
		if errors.Is(err, session.ErrNotFound) {
			return ErrUnauthenticated
		}
		return err
	}

	return s.sessions.Delete(ctx, sessionID)
}

func validEmail(email string) bool {
	if email == "" || len(email) > maxEmailLength {
		return false
	}
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}

func validPassword(password string) bool {
	return len(password) >= minPasswordLength && len(password) <= maxPasswordLength
}
