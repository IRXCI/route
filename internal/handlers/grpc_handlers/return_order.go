package grpchandlers

import (
	"context"
	"log"

	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/tracing"
)

func (i *Implementation) ReturnOrder(ctx context.Context, req *desc.OrderIdRequest) (*desc.OrderResponse, error) {
	ctx, span := tracing.Tracer().Start(ctx, "ReturnOrder")
	defer span.End()
	err := i.uc.ReturnOrder(ctx, int(req.GetOrderId()))
	if err != nil {
		return nil, cstmErr.GRPCError(err)
	}
	log.Printf("ReturnOrder: %v", req)
	return &desc.OrderResponse{
		Status:  desc.OrderStatus_ORDER_STATUS_DELETED,
		OrderId: req.GetOrderId(),
	}, nil
}
