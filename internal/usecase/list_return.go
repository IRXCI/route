package usecase

import (
	"context"
	"fmt"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

func (uc *orderUseCase) ListReturns(ctx context.Context,
	pagination *pvzmodel.Pagination) ([]pvzmodel.Order, error) {
	cacheKey := fmt.Sprintf("returns:page%d:limit%d", pagination.Page, pagination.CountOnPage)
	if cached, found := uc.cache.Get(cacheKey); found {
		if returns, ok := cached.([]pvzmodel.Order); ok {
			return returns, nil
		}
	}

	returns, err := uc.store.ListReturns(ctx, pagination)
	if err != nil {
		return nil, err
	}

	uc.cache.Set(cacheKey, returns)

	return returns, nil
}
