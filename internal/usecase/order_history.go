package usecase

import (
	"context"
	"fmt"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

func (uc *orderUseCase) GetOrderHistory(ctx context.Context,
	pagination *pvzmodel.Pagination) ([]pvzmodel.OrderHistory, error) {
	cacheKey := fmt.Sprintf("orderhistory:page%d:limit%d", pagination.Page, pagination.CountOnPage)
	if cached, found := uc.cache.Get(cacheKey); found {
		if history, ok := cached.([]pvzmodel.OrderHistory); ok {
			return history, nil
		}
	}

	history, err := uc.store.GetOrderHistory(ctx, pagination)
	if err != nil {
		return nil, err
	}

	uc.cache.Set(cacheKey, history)

	return history, nil
}
