package sqlstore

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *SQLStore) GetOrderHistory(ctx context.Context,
	pagination *pvzmodel.Pagination) ([]pvzmodel.OrderHistory, error) {
	query := `SELECT id, order_id, status, created_at 
		FROM order_history 
		ORDER BY created_at DESC`

	var args []interface{}

	if pagination != nil {
		query += " OFFSET $1 LIMIT $2"
		offset := (pagination.Page - 1) * pagination.CountOnPage
		args = append(args, offset, pagination.CountOnPage)
	}

	rows, err := s.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying history: %w", err)
	}
	defer rows.Close()

	history, err := pgx.CollectRows(rows, pgx.RowToStructByName[pvzmodel.OrderHistory])
	if err != nil {
		return nil, fmt.Errorf("scanning history: %w", err)
	}

	if len(history) == 0 {
		return nil, cstmErr.ErrOrderNotFound
	}

	return history, nil
}
