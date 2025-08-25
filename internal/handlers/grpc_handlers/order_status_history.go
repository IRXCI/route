package grpchandlers

import (
	"context"
	"log"

	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/tracing"
)

func (i *Implementation) GetOrderHistory(ctx context.Context, req *desc.OrderHistoryRequest) (*desc.OrderHistoryResponse, error) {
	ctx, span := tracing.Tracer().Start(ctx, "GetOrderStatusHistory")
	defer span.End()

	history, err := i.uc.GetOrderStatusHistory(ctx, int(req.GetOrderId()))
	if err != nil {
		return nil, cstmErr.GRPCError(err)
	}

	historyResponse := i.toProtoHistoryList(history)

	for _, ret := range historyResponse {
		log.Printf("STATUS: %v %v %v",
			ret.OrderId,
			ret.Status,
			ret.CreatedAt,
		)
	}

	return &desc.OrderHistoryResponse{
		History: historyResponse,
	}, nil
}
