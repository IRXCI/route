package usecase

import (
	"context"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

func (uc *orderUseCase) ImportOrders(ctx context.Context, orders []pvzmodel.Order) (int, error) {

	if len(orders) == 0 {
		return 0, nil
	}

	return uc.store.ImportOrders(ctx, orders)
}
