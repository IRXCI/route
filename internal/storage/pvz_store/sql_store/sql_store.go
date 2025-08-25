package sqlstore

import (
	"context"

	"github.com/jackc/pgx/v5"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/storage"
)

type SQLStore struct {
	db storage.Storage
}

func New(db storage.Storage) *SQLStore {
	return &SQLStore{
		db: db,
	}
}

func (s *SQLStore) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.db.WithinTransaction(ctx, fn)
}

func (s *SQLStore) Exec(ctx context.Context, query string, args ...any) error {
	_, err := s.db.Exec(ctx, query, args...)
	return err
}

func (s *SQLStore) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	return s.db.Query(ctx, query, args...)
}

func (s *SQLStore) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	return s.db.QueryRow(ctx, query, args...)
}
