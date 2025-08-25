package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	ReadDSN  string
	WriteDSN string
}

func (c *Config) CreatePools(ctx context.Context) (*pgxpool.Pool, *pgxpool.Pool, error) {
	readPool, err := pgxpool.New(ctx, c.ReadDSN)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create read pool: %w", err)
	}

	writePool, err := pgxpool.New(ctx, c.WriteDSN)
	if err != nil {
		readPool.Close()
		return nil, nil, fmt.Errorf("failed to create write pool: %w", err)
	}

	return readPool, writePool, nil
}
