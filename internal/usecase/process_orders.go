package usecase

import (
	"context"
	"time"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service/order_validator"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/cstm_metrics"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (uc *orderUseCase) ProcessOrders(ctx context.Context, _ int,
	action string, orderIDs []int) ([]int, []int, error) {
	var success []int
	var errors []int

	switch action {
	case "issue":
		for _, id := range orderIDs {
			if err := uc.issueOrder(ctx, id); err != nil {
				errors = append(errors, id)
			} else {
				success = append(success, id)
				cstm_metrics.OrdersIssued.Inc()

				uc.cache.Purge()
			}
		}
	case "return":
		for _, id := range orderIDs {
			if err := uc.returnOrder(ctx, id); err != nil {
				errors = append(errors, id)
			} else {
				success = append(success, id)

				uc.cache.Purge()
			}
		}
	default:
		return nil, nil, cstmErr.ErrValidationFailed
	}

	return success, errors, nil
}

func (uc *orderUseCase) issueOrder(ctx context.Context, orderID int) error {
	order, err := uc.store.GetOrderByID(ctx, orderID)
	if err != nil {
		return err
	}

	if err := order_validator.ValidateForIssue(order); err != nil {
		return err
	}

	now := time.Now()
	order.IssuedAt = &now
	order.Status = utils.StatusAccepted

	err = uc.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := uc.store.UpdateOrder(txCtx, *order); err != nil {
			return err
		}

		event := service.CreateEventForMethod(utils.MethodProcess,
			order.ID, order.UserID, utils.ActionIssue)
		if err := uc.store.InsertOutbox(txCtx, event); err != nil {
			return err
		}

		return nil
	})

	return err
}

func (uc *orderUseCase) returnOrder(ctx context.Context, orderID int) error {
	order, err := uc.store.GetOrderByID(ctx, orderID)
	if err != nil {
		return err
	}

	if err := order_validator.ValidateForReturn(order); err != nil {
		return err
	}

	order.Status = utils.StatusReturned

	err = uc.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := uc.store.UpdateOrder(txCtx, *order); err != nil {
			return err
		}

		event := service.CreateEventForMethod(utils.MethodProcess,
			order.ID, order.UserID, utils.ActionReturn)
		if err := uc.store.InsertOutbox(txCtx, event); err != nil {
			return err
		}

		return nil
	})

	return err
}
