package jsonstore

import (
	"context"
	"sort"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *JSONStore) OrderStatusHistory(ctx context.Context, orderID int) ([]pvzmodel.OrderHistory, error) {
	history := make([]pvzmodel.OrderHistory, 0, len(s.data.History))

	for _, order := range s.data.History {
		if order.OrderID == orderID {
			history = append(history, order)
		}
	}

	if len(history) == 0 {
		return []pvzmodel.OrderHistory{}, cstmErr.ErrOrderNotFound
	}

	sort.Slice(history, func(i, j int) bool {
		return history[i].Timestamp.After(history[j].Timestamp)
	})

	return history, nil
}
