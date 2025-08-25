package tests

import (
	"context"

	"github.com/stretchr/testify/require"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/storage"
)

type DBHelper struct {
	pool *storage.Database
	ctx  context.Context
}

func NewDBHelper(ctx context.Context, pool *storage.Database) *DBHelper {
	return &DBHelper{
		ctx:  ctx,
		pool: pool,
	}
}

func (h *DBHelper) PrepareTestDB(t require.TestingT) {
	_, err := h.pool.Pool().Exec(h.ctx, "TRUNCATE order_history, orders, order_statuses RESTART IDENTITY CASCADE;")
	require.NoError(t, err)

	_, err = h.pool.Pool().Exec(h.ctx, `
		INSERT INTO order_statuses (name) VALUES 
			('expected'), ('accepted'), ('returned'), ('deleted')
		ON CONFLICT (name) DO NOTHING;
	`)
	require.NoError(t, err)
}
