package ratelimit

import "errors"

var ErrLimited = errors.New("ratelimit: limit exceeded")
