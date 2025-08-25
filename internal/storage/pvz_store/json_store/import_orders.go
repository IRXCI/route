package jsonstore

import (
	"context"
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *JSONStore) ImportOrders(ctx context.Context, orders []pvzmodel.Order) (int, error) {
	now := time.Now()
	existingIDs := make(map[int]bool)

	for _, order := range s.data.Orders {
		existingIDs[order.ID] = true
	}

	var importedCount int
	for _, order := range orders {
		if existingIDs[order.ID] {
			return importedCount, cstmErr.ErrOrderAlreadyExists
		}

		newOrder := pvzmodel.Order{
			ID:        order.ID,
			UserID:    order.UserID,
			ExpiresAt: order.ExpiresAt,
			Status:    utils.StatusExpects,
			CreatedAt: now,
			UpdatedAt: now,
		}

		s.data.Orders = append(s.data.Orders, newOrder)
		s.data.History = append(s.data.History, pvzmodel.OrderHistory{
			OrderID:   order.ID,
			Status:    utils.StatusExpects,
			Timestamp: now,
		})

		existingIDs[order.ID] = true
		importedCount++
	}

	if err := s.save(); err != nil {
		return importedCount, err
	}

	return importedCount, nil
}
