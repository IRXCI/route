package sqlstore

import (
	"context"
	"errors"
	"fmt"
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *SQLStore) ImportOrders(ctx context.Context, orders []pvzmodel.Order) (int, error) {
	var importedCount int
	err := s.WithinTransaction(ctx, func(ctx context.Context) error {
		now := time.Now()

		for _, order := range orders {
			existingOrder, err := s.GetOrderByID(ctx, order.ID)
			if err != nil && !errors.Is(err, cstmErr.ErrOrderNotFound) {
				return fmt.Errorf("checking order existence: %w", err)
			}

			if existingOrder != nil {
				existingOrder.Status = order.Status
				existingOrder.UpdatedAt = now
				err = s.UpdateOrder(ctx, *existingOrder)
				if err != nil {
					return fmt.Errorf("updating order: %w", err)
				}
			} else {
				order.Status = utils.StatusExpects
				order.CreatedAt = now
				order.UpdatedAt = now
				err = s.SaveOrder(ctx, &order)
				if err != nil {
					return fmt.Errorf("inserting order: %w", err)
				}
			}

			importedCount++
		}

		return nil
	})

	if err != nil {
		return importedCount, err
	}

	return importedCount, nil
}
