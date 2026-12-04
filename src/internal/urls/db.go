package urls

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	CreateURL(ctx context.Context, originalURL, shortCode string) (URL, error)
	URLByShortCode(ctx context.Context, shortCode string) (URL, error)
	URLByOriginalURL(ctx context.Context, originalURL string) (URL, error)
	CreateUserURL(ctx context.Context, userID, urlID int64) error
	ListUserURLs(ctx context.Context, userID int64, limit int, cursor string) ([]URL, string, error)
	SoftDeleteUserURL(ctx context.Context, userID, urlID int64) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}
