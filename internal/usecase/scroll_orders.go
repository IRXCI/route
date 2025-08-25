package usecase

import (
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

func (uc *orderUseCase) ScrollOrders(userID int) ([]pvzmodel.Order, error) {
	return uc.store.ScrollOrders(userID)
}
