package usecase

import (
	"context"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
)

func (uc *orderUseCase) ListOrders(ctx context.Context, userID int, inPVZ bool,
	lastN *int, pagination *pvzmodel.Pagination) ([]pvzmodel.Order, int32, error) {
	var statusFilter *string
	if inPVZ {
		status := utils.StatusExpects
		statusFilter = &status
	}

	orders, total, err := uc.store.ListOrders(ctx, userID, statusFilter, lastN, pagination)
	if err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}
