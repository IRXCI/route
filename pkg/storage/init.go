package storage

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Init(ctx context.Context) (*Manager, error) {

	readPool, err := pgxpool.New(ctx, os.Getenv("DB_DSN"))
	if err != nil {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	writePool, err := pgxpool.New(ctx, os.Getenv("DB_DSN"))
	if err != nil {
		readPool.Close()
		return nil, fmt.Errorf("failed to create write pool: %w", err)
	}

	readDB := NewDatabase(readPool)
	writeDB := NewDatabase(writePool)

	return NewManager(readDB, writeDB, NewDefaultLogger()), nil
}
