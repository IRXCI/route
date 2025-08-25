package jsonstore

import (
	"context"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *JSONStore) ListReturns(ctx context.Context, pagination *pvzmodel.Pagination) ([]pvzmodel.Order, error) {
	var returns []pvzmodel.Order
	for _, r := range s.data.Returns {
		for _, o := range s.data.Orders {
			if o.ID == r.OrderID {
				returns = append(returns, o)
				break
			}
		}
	}

	if len(returns) == 0 {
		return nil, cstmErr.ErrOrderNotFound
	}

	if pagination != nil {
		start := int((pagination.Page - 1) * pagination.CountOnPage)
		if start >= len(returns) {
			return nil, cstmErr.ErrOrderNotFound
		}
		end := start + int(pagination.CountOnPage)
		if end > len(returns) {
			end = len(returns)
		}
		returns = returns[start:end]
	}

	return returns, nil
}
