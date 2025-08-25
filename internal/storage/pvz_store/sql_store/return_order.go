package sqlstore

import (
	"context"
	"fmt"
	"time"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
)

func (s *SQLStore) ReturnOrder(ctx context.Context, ordID int, userID int) error {
	return s.WithinTransaction(ctx, func(ctx context.Context) error {
		now := time.Now()

		err := s.Exec(ctx,
			`UPDATE orders 
			SET status = $1, returned_at = $2, updated_at = $3 
			WHERE order_id = $4`,
			utils.StatusDeleted, now, now, ordID)
		if err != nil {
			return fmt.Errorf("updating order: %w", err)
		}

		err = s.Exec(ctx,
			`INSERT INTO order_history (order_id, status) VALUES ($1, $2)`,
			ordID, utils.StatusDeleted)
		if err != nil {
			return fmt.Errorf("adding history: %w", err)
		}

		return nil
	})
}
