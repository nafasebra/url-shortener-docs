package urls

import "errors"

// Domain errors returned by the URL service and mapped to HTTP statuses by the
// URL handler.
var (
	ErrInvalidURL          = errors.New("urls: invalid url")
	ErrNotFound            = errors.New("urls: url not found")
	ErrNotOwner            = errors.New("urls: url does not belong to user")
	ErrRateLimited         = errors.New("urls: rate limit exceeded")
	ErrShortCodeConflict   = errors.New("urls: short code already exists")
	ErrOriginalURLConflict = errors.New("urls: original url already exists")
	ErrShortCodeExhausted  = errors.New("urls: could not generate a unique short code")
)
