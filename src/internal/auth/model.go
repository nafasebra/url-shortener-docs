package auth

import "time"

// User is a registered account. PasswordHash is never exposed over HTTP.
type User struct {
	ID           int64
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
