package urls

import "errors"

var (
	ErrInvalidURL = errors.New("urls: invalid url")
	ErrNotFound   = errors.New("urls: url not found")
	ErrNotOwner   = errors.New("urls: url does not belong to user")
)
