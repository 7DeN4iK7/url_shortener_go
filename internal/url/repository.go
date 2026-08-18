package url

import (
	"context"
	"errors"
	"fmt"

	"github.com/7DeN4iK7/url_shortener_go/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

var (
	ErrDatabase    = errors.New("database error")
	ErrURLNotFound = errors.New("Url not found")
)

func NewRepository(cfg config.PostgresConfig) (*PostgresRepository, error) {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.SSLMode)
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, err
	}

	return &PostgresRepository{pool: pool}, nil
}

func (r *PostgresRepository) GetURLForRedirect(
	ctx context.Context,
	id int64,
) (string, error) {
	var url string

	err := r.pool.QueryRow(
		ctx,
		`UPDATE urls
         SET visits = visits + 1
         WHERE id = $1
         RETURNING url`,
		id,
	).Scan(&url)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrURLNotFound
		}

		return "", ErrDatabase
	}

	return url, nil
}

func (r *PostgresRepository) Close() {
	r.pool.Close()
}

func (r *PostgresRepository) SaveUrl(ctx context.Context, url string) (int64, error) {
	var id int64

	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO urls (url)
		 VALUES ($1)
		 RETURNING id`,
		url,
	).Scan(&id)

	if err != nil {
		return 0, ErrDatabase
	}

	return id, nil
}
