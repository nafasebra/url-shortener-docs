package ratelimit

import "errors"

// ErrLimited indicates that a rate-limit window rejected the request.
var ErrLimited = errors.New("ratelimit: limit exceeded")
