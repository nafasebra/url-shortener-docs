package urls

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

var errInvalidCursor = errors.New("urls: invalid cursor")

// listCursor stores the ordering key of the last row on a page.
type listCursor struct {
	createdAt time.Time
	id        int64
}

// encodeCursor serializes the created_at/id ordering key.
func encodeCursor(createdAt time.Time, id int64) string {
	raw := strconv.FormatInt(createdAt.UTC().UnixNano(), 10) + ":" + strconv.FormatInt(id, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// decodeCursor parses and validates a cursor produced by encodeCursor.
func decodeCursor(value string) (listCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return listCursor{}, errInvalidCursor
	}
	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return listCursor{}, errInvalidCursor
	}
	nanos, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return listCursor{}, errInvalidCursor
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || id <= 0 {
		return listCursor{}, errInvalidCursor
	}
	return listCursor{createdAt: time.Unix(0, nanos).UTC(), id: id}, nil
}
