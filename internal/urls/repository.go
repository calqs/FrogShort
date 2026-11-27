package urls

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/calqs/frogshort/pkg/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrURLNotFound = errors.New("url not found")

type Repository struct {
	db    *pgxpool.Pool
	table string
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return NewRepositoryWithSchema(pool, db.GetDBSchema())
}

func NewRepositoryWithSchema(pool *pgxpool.Pool, schema string) *Repository {
	schema = strings.TrimSpace(schema)
	if schema == "" {
		schema = "frogshort"
	}
	return &Repository{
		db:    pool,
		table: pgx.Identifier{schema, "urls"}.Sanitize(),
	}
}

func (r *Repository) InsertURL(
	ctx context.Context,
	code, longURL string,
) error {
	query := fmt.Sprintf(`INSERT INTO %s (code, long_url) VALUES ($1, $2)`, r.table)
	_, err := r.db.Exec(ctx, query, code, longURL)
	return err
}

func (r *Repository) GetURL(ctx context.Context, code string) (string, error) {
	var longURL string
	query := fmt.Sprintf(`SELECT long_url FROM %s WHERE code = $1`, r.table)
	err := r.db.QueryRow(ctx, query, code).Scan(&longURL)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrURLNotFound
	}
	return longURL, err
}
