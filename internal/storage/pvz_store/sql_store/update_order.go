package sqlstore

import (
	"context"
	"fmt"
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

func (s *SQLStore) UpdateOrder(ctx context.Context, order pvzmodel.Order) error {
	return s.WithinTransaction(ctx, func(ctx context.Context) error {
		now := time.Now()

		err := s.Exec(ctx,
			`UPDATE orders SET 
				status = $1,
				package = $2,
				weight = $3,
				price = $4,
				issued_at = $5,
				returned_at = $6,
				courier_id = $7,
				updated_at = $8
			WHERE order_id = $9`,
			order.Status,
			order.Package, order.Weight, order.Price,
			order.IssuedAt, order.ReturnedAt, order.CourierID,
			now, order.ID)
		if err != nil {
			return fmt.Errorf("updating order: %w", err)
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
