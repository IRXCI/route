package grpchandlers

import (
	"context"
	"log"
	"sync"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/tracing"
)

func (i *Implementation) ProcessOrders(ctx context.Context, req *desc.ProcessOrdersRequest) (*desc.ProcessResult, error) {
	ctx, span := tracing.Tracer().Start(ctx, "ProcessOrders")
	defer span.End()

	userID := int(req.GetUserId())
	action := i.validateAction(req.GetAction())
	orderIDs := i.convertToInt(req.GetOrderIds())

	wp := app.GetGlobalPool()
	total := len(orderIDs)
	resultCh := make(chan app.Result, total)
	var mu sync.Mutex
	var wg sync.WaitGroup

	success := make([]int, 0)
	errors := make([]int, 0)

	for _, orderID := range orderIDs {
		wg.Add(1)
		orderIDCopy := orderID

		wp.Submit(app.Task{
			Job: func() app.Result {
				succ, errs, _ := i.uc.ProcessOrders(ctx, userID, action, []int{orderIDCopy})
				return app.Result{Payload: struct {
					Success []int
					Errors  []int
				}{succ, errs}, Err: nil}
			},
			ReplyCh: resultCh,
		})

		go func() {
			defer wg.Done()
			res := <-resultCh
			payload := res.Payload.(struct {
				Success []int
				Errors  []int
			})
			mu.Lock()
			if len(payload.Success) > 0 {
				success = append(success, payload.Success...)
			}
			if len(payload.Errors) > 0 {
				errors = append(errors, payload.Errors...)
			}
			mu.Unlock()
		}()
	}

	wg.Wait()

	log.Printf("PROCESS: %v", success)
	log.Printf("ERROR: %v", errors)
	return &desc.ProcessResult{
		Processed: i.convertToUint(success),
		Errors:    i.convertToUint(errors),
	}, nil
}

func (i *Implementation) validateAction(act desc.ActionType) string {
	var action string

	switch act {
	case desc.ActionType_ACTION_TYPE_UNSPECIFIED:
		action = ""
	case desc.ActionType_ACTION_TYPE_ISSUE:
		action = "issue"
	case desc.ActionType_ACTION_TYPE_RETURN:
		action = "return"
	}

	return action
}

func (i *Implementation) convertToInt(ids []uint64) []int {
	res := make([]int, 0, len(ids))
	for _, v := range ids {
		res = append(res, int(v))
	}

	return res
}

func (i *Implementation) convertToUint(ids []int) []uint64 {
	res := make([]uint64, 0, len(ids))
	for _, v := range ids {
		res = append(res, uint64(v))
	}

	return res
}
