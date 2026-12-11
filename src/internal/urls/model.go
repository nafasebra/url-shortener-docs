package urls

import "time"

// URL is a globally unique original URL and its short code.
type URL struct {
	ID          int64
	OriginalURL string
	ShortCode   string
	CreatedAt   time.Time
}

// UserURL is an ownership association between a user and a global URL.
type UserURL struct {
	UserID    int64
	URLID     int64
	CreatedAt time.Time
	DeletedAt *time.Time
}
