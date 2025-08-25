package usecase

import (
	"context"
	"strings"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (uc *orderUseCase) AcceptOrder(ctx context.Context, params *pvzmodel.Order) (*pvzmodel.Order, error) {
	order, err := uc.buildOrder(params)
	if err != nil {
		return nil, err
	}

	exists, _ := uc.store.GetOrderByID(ctx, order.ID)
	if exists != nil {
		return nil, cstmErr.ErrOrderAlreadyExists
	}

	err = uc.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := uc.store.SaveOrder(txCtx, order); err != nil {
			return err
		}

		event := service.CreateEventForMethod(utils.MethodAccept, order.ID, order.UserID, utils.NoAction)
		if err := uc.store.InsertOutbox(txCtx, event); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	uc.cache.Purge()
	return order, nil
}

func (uc *orderUseCase) buildOrder(params *pvzmodel.Order) (*pvzmodel.Order, error) {
	pack := strings.Split(params.Package, "+")
	if params.Package == "" {
		pack = []string{}
	}

	processed, err := uc.packages.Process(params.Weight, params.Price, pack)
	if err != nil {
		return nil, err
	}

	return &pvzmodel.Order{
		ID:        params.ID,
		UserID:    params.UserID,
		ExpiresAt: params.ExpiresAt,
		Status:    utils.StatusExpects,
		Package:   params.Package,
		Weight:    processed.Weight,
		Price:     processed.Price,
	}, nil
}
