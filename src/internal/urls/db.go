package urls

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the persistence operations required by the URL service.
type Repository interface {
	CreateURL(ctx context.Context, originalURL, shortCode string) (URL, error)
	URLByShortCode(ctx context.Context, shortCode string) (URL, error)
	URLByOriginalURL(ctx context.Context, originalURL string) (URL, error)
	CreateUserURL(ctx context.Context, userID, urlID int64) error
	ListUserURLs(ctx context.Context, userID int64, limit int, cursor string) ([]URL, string, error)
	SoftDeleteUserURL(ctx context.Context, userID, urlID int64) error
}

// PostgresRepository stores global URLs and per-user ownership associations.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository returns a repository backed by the given pool.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// CreateURL inserts a new global URL and reports which unique constraint
// conflict occurred, if any.
func (r *PostgresRepository) CreateURL(ctx context.Context, originalURL, shortCode string) (URL, error) {
	const query = `
		INSERT INTO urls (original_url, short_code)
		VALUES ($1, $2)
		RETURNING id, original_url, short_code, created_at`

	var url URL
	err := r.pool.QueryRow(ctx, query, originalURL, shortCode).
		Scan(&url.ID, &url.OriginalURL, &url.ShortCode, &url.CreatedAt)
	if err != nil {
		return URL{}, mapURLInsertError(err)
	}
	return url, nil
}

// URLByShortCode looks up a global URL by its short code.
func (r *PostgresRepository) URLByShortCode(ctx context.Context, shortCode string) (URL, error) {
	const query = `
		SELECT id, original_url, short_code, created_at
		FROM urls
		WHERE short_code = $1`

	var url URL
	err := r.pool.QueryRow(ctx, query, shortCode).
		Scan(&url.ID, &url.OriginalURL, &url.ShortCode, &url.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return URL{}, ErrNotFound
		}
		return URL{}, err
	}
	return url, nil
}

// URLByOriginalURL looks up the globally deduplicated URL for an original URL.
func (r *PostgresRepository) URLByOriginalURL(ctx context.Context, originalURL string) (URL, error) {
	const query = `
		SELECT id, original_url, short_code, created_at
		FROM urls
		WHERE original_url = $1`

	var url URL
	err := r.pool.QueryRow(ctx, query, originalURL).
		Scan(&url.ID, &url.OriginalURL, &url.ShortCode, &url.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return URL{}, ErrNotFound
		}
		return URL{}, err
	}
	return url, nil
}

// CreateUserURL creates an active ownership association or restores the most
// recent soft-deleted one.
func (r *PostgresRepository) CreateUserURL(ctx context.Context, userID, urlID int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var active bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM user_urls
			WHERE user_id = $1 AND url_id = $2 AND deleted_at IS NULL
		)`, userID, urlID).Scan(&active); err != nil {
		return err
	}
	if active {
		return tx.Commit(ctx)
	}

	tag, err := tx.Exec(ctx, `
		UPDATE user_urls
		SET deleted_at = NULL
		WHERE ctid = (
			SELECT ctid FROM user_urls
			WHERE user_id = $1 AND url_id = $2 AND deleted_at IS NOT NULL
			ORDER BY created_at DESC
			LIMIT 1
		)`, userID, urlID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil
		}
		return err
	}

	if tag.RowsAffected() == 0 {
		_, err = tx.Exec(ctx, `
			INSERT INTO user_urls (user_id, url_id)
			VALUES ($1, $2)
			ON CONFLICT (user_id, url_id) WHERE deleted_at IS NULL DO NOTHING`,
			userID, urlID)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		if isUniqueViolation(err) {
			return nil
		}
		return err
	}
	return nil
}

// ListUserURLs returns active user URLs ordered newest first and the cursor for
// the next page when more rows exist.
func (r *PostgresRepository) ListUserURLs(ctx context.Context, userID int64, limit int, cursor string) ([]URL, string, error) {
	if limit <= 0 {
		limit = 20
	}

	var afterCreated *time.Time
	var afterID int64
	if cursor != "" {
		decoded, err := decodeCursor(cursor)
		if err != nil {
			return nil, "", err
		}
		created := decoded.createdAt
		afterCreated = &created
		afterID = decoded.id
	}

	const query = `
		SELECT urls.id, urls.original_url, urls.short_code, user_urls.created_at
		FROM user_urls
		JOIN urls ON urls.id = user_urls.url_id
		WHERE user_urls.user_id = $1
		  AND user_urls.deleted_at IS NULL
		  AND ($2::timestamptz IS NULL OR (user_urls.created_at, urls.id) < ($2::timestamptz, $3::bigint))
		ORDER BY user_urls.created_at DESC, urls.id DESC
		LIMIT $4`

	rows, err := r.pool.Query(ctx, query, userID, afterCreated, afterID, limit+1)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	result := make([]URL, 0, limit)
	for rows.Next() {
		var url URL
		if err := rows.Scan(&url.ID, &url.OriginalURL, &url.ShortCode, &url.CreatedAt); err != nil {
			return nil, "", err
		}
		result = append(result, url)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}

	nextCursor := ""
	if len(result) > limit {
		result = result[:limit]
		last := result[len(result)-1]
		nextCursor = encodeCursor(last.CreatedAt, last.ID)
	}
	return result, nextCursor, nil
}

// SoftDeleteUserURL sets deleted_at on the user's active association.
func (r *PostgresRepository) SoftDeleteUserURL(ctx context.Context, userID, urlID int64) error {
	const query = `
		UPDATE user_urls
		SET deleted_at = now()
		WHERE user_id = $1 AND url_id = $2 AND deleted_at IS NULL`

	tag, err := r.pool.Exec(ctx, query, userID, urlID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// mapURLInsertError maps PostgreSQL unique violations to domain errors.
func mapURLInsertError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch {
		case strings.Contains(pgErr.ConstraintName, "short_code"):
			return ErrShortCodeConflict
		case strings.Contains(pgErr.ConstraintName, "original_url"):
			return ErrOriginalURLConflict
		}
	}
	return err
}

// isUniqueViolation reports whether err is a PostgreSQL unique violation.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
