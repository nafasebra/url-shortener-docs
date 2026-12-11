package auth

import "errors"

// Domain errors returned by the auth service and mapped to HTTP statuses by
// the auth handler.
var (
	ErrEmailTaken         = errors.New("auth: email is already registered")
	ErrInvalidCredentials = errors.New("auth: invalid email or password")
	ErrInvalidEmail       = errors.New("auth: invalid email")
	ErrInvalidPassword    = errors.New("auth: invalid password")
	ErrUserNotFound       = errors.New("auth: user not found")
	ErrRateLimited        = errors.New("auth: rate limit exceeded")
	ErrUnauthenticated    = errors.New("auth: not authenticated")
)
