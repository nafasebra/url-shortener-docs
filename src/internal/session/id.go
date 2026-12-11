package session

import (
	"crypto/rand"
	"encoding/base64"
)

// NewID returns a cryptographically secure, URL-safe session ID.
func NewID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
