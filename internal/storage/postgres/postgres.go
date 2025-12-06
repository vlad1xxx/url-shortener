package postgres

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	db      *pgxpool.Pool
	builder sq.StatementBuilderType
}

func New(ctx context.Context, storagePath string) (*Storage, error) {
	pool, err := pgxpool.New(ctx, storagePath)
	if err != nil {
		return nil, err
	}

	return &Storage{db: pool, builder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar)}, nil
}

func (s *Storage) Close() {
	if s.db != nil {
		s.db.Close()
	}
}

func (s *Storage) SaveURL(ctx context.Context, urlToSave string, alias string) (int64, error) {
	const op = "storage.postgres.SaveURL"

	query, args, err := s.builder.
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

	query, args, err := s.builder.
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
