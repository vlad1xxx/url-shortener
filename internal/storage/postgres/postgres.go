package postgres

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

type Storage struct {
	db *pgxpool.Pool
}

func New(ctx context.Context, storagePath string) (*Storage, error) {
	pool, err := pgxpool.New(ctx, storagePath)
	if err != nil {
		return nil, err
	}

	return &Storage{db: pool}, nil
}

func (s *Storage) Close() {
	if s.db != nil {
		s.db.Close()
	}
}

func (s *Storage) CreateURLsTable(ctx context.Context) error {
	const op = "storage.postgres.CreateURlsTable"

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS urls (
	    id SERIAL PRIMARY KEY,
	    alias TEXT NOT NULL UNIQUE,
	    url TEXT NOT NULL
	);`

	_, err := s.db.Exec(ctx, createTableSQL)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	createIndexSQL := `
	CREATE INDEX IF NOT EXISTS idx_alias ON urls(alias);`

	_, err = s.db.Exec(ctx, createIndexSQL)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Storage) SaveURL(ctx context.Context, urlToSave string, alias string) (int64, error) {
	const op = "storage.postgres.SaveURL"

	query, args, err := psql.
		Insert("urls").
		Columns("alias", "url").
		Values(alias, urlToSave).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return -1, fmt.Errorf("%s: %w", op, err)
	}

	var id int64
	err = s.db.QueryRow(ctx, query, args...).Scan(&id)
	if err != nil {
		return -1, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) GetURL(ctx context.Context, alias string) (string, error) {
	const op = "storage.postgres.GetURL"

	query, args, err := psql.
		Select("url").
		From("urls").
		Where(sq.Eq{"alias": alias}).
		ToSql()
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	var resURL string
	err = s.db.QueryRow(ctx, query, args...).Scan(&resURL)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	return resURL, nil
}
