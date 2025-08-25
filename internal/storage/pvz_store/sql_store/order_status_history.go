package sqlstore

import (
	"context"
	"fmt"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *SQLStore) OrderStatusHistory(ctx context.Context,
	orderID int) ([]pvzmodel.OrderHistory, error) {
	query := `SELECT id, order_id, status, created_at 
		FROM order_history 
		WHERE order_id = $1 
		ORDER BY created_at DESC`

	rows, err := s.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("querying order history: %w", err)
	}
	defer rows.Close()

	var history []pvzmodel.OrderHistory
	for rows.Next() {
		var h pvzmodel.OrderHistory
		err := rows.Scan(&h.ID, &h.OrderID, &h.Status, &h.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("scanning history: %w", err)
		}
		history = append(history, h)
	}

	if len(history) == 0 {
		return nil, cstmErr.ErrOrderNotFound
	}

	return history, nil
}
