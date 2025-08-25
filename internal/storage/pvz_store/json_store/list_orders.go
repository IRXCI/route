package jsonstore

import (
	"context"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *JSONStore) ListOrders(ctx context.Context, userID int, statusFilter *string,
	lastN *int, pagination *pvzmodel.Pagination) ([]pvzmodel.Order, int32, error) {
	var orders []pvzmodel.Order
	for _, o := range s.data.Orders {
		if o.UserID == userID {
			if statusFilter == nil || o.Status == *statusFilter {
				orders = append(orders, o)
			}
		}
	}

	if len(orders) == 0 {
		return nil, 0, cstmErr.ErrOrderNotFound
	}

	total := int32(len(orders))

	if lastN != nil && *lastN > 0 && *lastN < len(orders) {
		orders = orders[len(orders)-*lastN:]
	}

	if pagination != nil {
		start := int((pagination.Page - 1) * pagination.CountOnPage)
		if start >= len(orders) {
			return nil, total, cstmErr.ErrOrderNotFound
		}
		end := start + int(pagination.CountOnPage)
		if end > len(orders) {
			end = len(orders)
		}
		orders = orders[start:end]
	}

	return orders, total, nil
}
