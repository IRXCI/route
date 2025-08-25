package grpchandlers

import (
	"context"
	"log"
	"sync"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/tracing"
)

func (i *Implementation) ImportOrders(ctx context.Context, req *desc.ImportOrdersRequest) (*desc.ImportResult, error) {
	ctx, span := tracing.Tracer().Start(ctx, "ImportOrders")
	defer span.End()

	wp := app.GetGlobalPool()

	total := len(req.Orders)
	importResults := make([]error, total)

	resultCh := make(chan app.Result, total)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for idx, orderReq := range req.Orders {
		wg.Add(1)
		orderReqCopy := orderReq

		wp.Submit(app.Task{
			Job: func() app.Result {
				orderID, userID, expiresAt, weight, price := i.convertFields(orderReqCopy)
				packageType := i.parsePackage(orderReqCopy.GetPackage())

				order := i.сreateOrderRequest(orderID, userID, expiresAt, weight, price, packageType)
				_, err := i.uc.ImportOrders(ctx, []pvzmodel.Order{*order})

				return app.Result{Payload: nil, Err: err}
			},
			ReplyCh: resultCh,
		})

		go func() {
			defer wg.Done()
			res := <-resultCh
			mu.Lock()
			importResults[idx] = res.Err
			mu.Unlock()
		}()
	}

	wg.Wait()

	imported := 0
	errors := make([]uint64, 0)

	for idx, err := range importResults {
		if err == nil {
			imported++
		} else {
			errors = append(errors, req.Orders[idx].GetOrderId())
		}
	}

	log.Printf("ORDERS_IMPORTED: %d, ERRORS: %d", imported, len(errors))
	return &desc.ImportResult{
		Imported: int32(imported),
		Errors:   errors,
	}, nil
}
