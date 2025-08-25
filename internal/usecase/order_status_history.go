package usecase

import (
	"context"
	"fmt"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

func (uc *orderUseCase) GetOrderStatusHistory(ctx context.Context,
	orderID int) ([]pvzmodel.OrderHistory, error) {
	cacheKey := fmt.Sprintf("orderstatushistory:%d", orderID)
	if cached, found := uc.cache.Get(cacheKey); found {
		if history, ok := cached.([]pvzmodel.OrderHistory); ok {
			return history, nil
		}
	}

	history, err := uc.store.OrderStatusHistory(ctx, orderID)
	if err != nil {
		return nil, err
	}

	uc.cache.Set(cacheKey, history)

	return history, nil
}
