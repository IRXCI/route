package app

import (
	pvzstore "gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
)

type PVZHandler struct {
	PVZ     pvzstore.PVZ
	OrderUC usecase.OrderUseCase
}

func NewPVZHandler(pvz pvzstore.PVZ, orderUC usecase.OrderUseCase) *PVZHandler {
	return &PVZHandler{
		PVZ:     pvz,
		OrderUC: orderUC,
	}
}
