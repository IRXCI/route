package sqlstore

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

func (s *SQLStore) ListOrders(ctx context.Context, userID int, statusFilter *string,
	lastN *int, pagination *pvzmodel.Pagination) ([]pvzmodel.Order, int32, error) {

	query := `SELECT 
		o.order_id, o.user_id, o.expires_at, o.status, o.package, o.weight, o.price, 
		o.issued_at, o.returned_at, o.courier_id, o.created_at, o.updated_at 
		FROM orders o
		WHERE o.user_id = $1`

	args := []any{userID}
	argPos := 2

	if statusFilter != nil {
		query += fmt.Sprintf(" AND o.status = $%d", argPos)
		args = append(args, *statusFilter)
		argPos++
	}

	var total int32
	countQuery := `SELECT COUNT(*) FROM (` + query + `) AS subq`
	err := s.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting orders: %w", err)
	}

	query += " ORDER BY o.created_at DESC"

	if lastN != nil && *lastN > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argPos)
		args = append(args, *lastN)
		argPos++
	}

	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.CountOnPage
		query += fmt.Sprintf(" OFFSET $%d LIMIT $%d", argPos, argPos+1)
		args = append(args, offset, pagination.CountOnPage)
	}

	rows, err := s.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("querying orders: %w", err)
	}
	defer rows.Close()

	orders, err := pgx.CollectRows(rows, pgx.RowToStructByName[pvzmodel.Order])
	if err != nil {
		return nil, 0, fmt.Errorf("scanning orders: %w", err)
	}

	return orders, total, nil
}
