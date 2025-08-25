package jsonstore

import (
	"context"
	"sort"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *JSONStore) GetOrderHistory(ctx context.Context, pagination *pvzmodel.Pagination) ([]pvzmodel.OrderHistory, error) {
	history := make([]pvzmodel.OrderHistory, len(s.data.History))

	copy(history, s.data.History)
	sort.Slice(history, func(i, j int) bool {
		return history[i].Timestamp.Before(history[j].Timestamp)
	})

	if len(history) == 0 {
		return nil, cstmErr.ErrOrderNotFound
	}

	size := len(s.data.History)
	if pagination != nil {
		start := int((pagination.Page - 1) * pagination.CountOnPage)
		if start >= size {
			return nil, cstmErr.ErrOrderNotFound
		}
		end := start + int(pagination.CountOnPage)
		if end > size {
			end = size
		}

		history = history[start:end]
	}

	return history, nil
}
