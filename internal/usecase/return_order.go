package usecase

import (
	"context"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service/order_validator"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
)

func (uc *orderUseCase) ReturnOrder(ctx context.Context, orderID int) error {
	order, err := uc.store.GetOrderByID(ctx, orderID)
	if err != nil {
		return err
	}

	if err := order_validator.ValidateOrderForReturn(order); err != nil {
		return err
	}

	err = uc.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := uc.store.ReturnOrder(txCtx, order.ID, order.UserID); err != nil {
			return err
		}

		event := service.CreateEventForMethod(utils.MethodReturn, order.ID, order.UserID, utils.NoAction)
		if err := uc.store.InsertOutbox(txCtx, event); err != nil {
			return err
		}

		return nil
	})

	uc.cache.Purge()
	return err
}
