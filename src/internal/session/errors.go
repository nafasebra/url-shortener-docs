package session

import "errors"

// ErrNotFound indicates that a session is missing or expired.
var ErrNotFound = errors.New("session: not found")
