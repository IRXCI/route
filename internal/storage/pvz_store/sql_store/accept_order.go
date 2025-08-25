package sqlstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *SQLStore) GetOrderByID(ctx context.Context, id int) (*pvzmodel.Order, error) {
	query := `SELECT 
		order_id, user_id, expires_at, status, package, weight, price,
		issued_at, returned_at, courier_id, created_at, updated_at
		FROM orders WHERE order_id = $1`

	rows, err := s.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	order, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[pvzmodel.Order])
	switch {
	case err == nil:
		return &order, nil
	case errors.Is(err, pgx.ErrNoRows):
		return nil, cstmErr.ErrOrderNotFound
	default:
		return nil, err
	}
}

func (s *SQLStore) SaveOrder(ctx context.Context, order *pvzmodel.Order) error {
	return s.WithinTransaction(ctx, func(ctx context.Context) error {
		err := s.QueryRow(ctx,
			`INSERT INTO orders (
				order_id, user_id, expires_at, status, package, 
				weight, price
			) VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING order_id`,
			order.ID, order.UserID, order.ExpiresAt, order.Status, order.Package,
			order.Weight, order.Price,
		).Scan(&order.ID)

		if err != nil {
			return fmt.Errorf("inserting order: %w", err)
		}

		err = s.Exec(ctx,
			`INSERT INTO order_history (order_id, status) VALUES ($1, $2)`,
			order.ID, order.Status)
		if err != nil {
			return fmt.Errorf("adding history: %w", err)
		}

		return nil
	})
}
