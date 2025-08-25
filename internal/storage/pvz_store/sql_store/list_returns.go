package sqlstore

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *SQLStore) ListReturns(ctx context.Context,
	pagination *pvzmodel.Pagination) ([]pvzmodel.Order, error) {
	const baseQuery = `
		SELECT 
			o.order_id, 
			o.user_id, 
			o.expires_at, 
			o.status, 
			o.package, 
			o.weight, 
			o.price, 
			o.issued_at, 
			o.returned_at, 
			o.courier_id, 
			o.created_at, 
			o.updated_at
		FROM orders o
		WHERE o.status IN ('returned', 'deleted')
		ORDER BY o.returned_at DESC`

	var query string
	var args []interface{}

	if pagination != nil {
		query = baseQuery + " OFFSET $1 LIMIT $2"
		offset := (pagination.Page - 1) * pagination.CountOnPage
		args = []interface{}{offset, pagination.CountOnPage}
	} else {
		query = baseQuery
	}

	rows, err := s.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying returns: %w", err)
	}
	defer rows.Close()

	orders, err := pgx.CollectRows(rows, pgx.RowToStructByName[pvzmodel.Order])
	if err != nil {
		return nil, fmt.Errorf("scanning orders: %w", err)
	}

	if len(orders) == 0 {
		return nil, cstmErr.ErrOrderNotFound
	}

	return orders, nil
}
