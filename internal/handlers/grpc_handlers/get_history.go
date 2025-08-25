package grpchandlers

import (
	"context"
	"log"
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/tracing"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) GetHistory(ctx context.Context, req *desc.GetHistoryRequest) (*desc.OrderHistoryList, error) {
	ctx, span := tracing.Tracer().Start(ctx, "GetOrderHistory")
	defer span.End()
	pagination, err := i.toPagination(req.GetPagination())
	if err != nil {
		return nil, cstmErr.GRPCError(err)
	}

	history, err := i.uc.GetOrderHistory(ctx, pagination)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	for _, entry := range history {
		log.Printf("HISTORY:  %v %v %s\n",
			entry.OrderID,
			entry.Status,
			entry.Timestamp.Format(time.DateOnly))
	}

	res := i.toProtoHistoryList(history)

	return &desc.OrderHistoryList{
		History: res,
	}, nil
}

func (i *Implementation) toProtoOrderStatus(status string) desc.OrderStatus {
	switch status {
	case utils.StatusExpects:
		return desc.OrderStatus_ORDER_STATUS_EXPECTS
	case utils.StatusAccepted:
		return desc.OrderStatus_ORDER_STATUS_ACCEPTED
	case utils.StatusReturned:
		return desc.OrderStatus_ORDER_STATUS_RETURNED
	case utils.StatusDeleted:
		return desc.OrderStatus_ORDER_STATUS_DELETED
	default:
		return desc.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
}

func (i *Implementation) toProtoHistoryList(history []pvzmodel.OrderHistory) []*desc.OrderHistory {
	result := make([]*desc.OrderHistory, 0, len(history))
	for _, h := range history {
		result = append(result, &desc.OrderHistory{
			OrderId:   uint64(h.OrderID),
			Status:    i.toProtoOrderStatus(h.Status),
			CreatedAt: timestamppb.New(h.Timestamp),
		})
	}
	return result
}
