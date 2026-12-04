package urls

import "time"

type URL struct {
	ID          int64
	OriginalURL string
	ShortCode   string
	CreatedAt   time.Time
}

type UserURL struct {
	UserID    int64
	URLID     int64
	CreatedAt time.Time
	DeletedAt *time.Time
}
