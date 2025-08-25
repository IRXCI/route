package grpchandlers

import (
	"context"
	"log"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/tracing"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) ListOrders(ctx context.Context, req *desc.ListOrdersRequest) (*desc.OrdersList, error) {
	ctx, span := tracing.Tracer().Start(ctx, "ListOrders")
	defer span.End()

	pagination, err := i.toPagination(req.GetPagination())
	if err != nil {
		return nil, cstmErr.GRPCError(err)
	}

	var lastN *int
	if req.LastN != nil {
		n := int(req.GetLastN())
		lastN = &n
	}

	orders, total, err := i.uc.ListOrders(ctx, int(req.GetUserId()), req.GetInPvz(), lastN, pagination)
	if err != nil {
		return nil, cstmErr.GRPCError(err)
	}

	ordersDesc := i.convertOrderModelToDesc(orders)

	for _, v := range orders {
		log.Printf("List: %v", utils.FormatOrder(v))
	}

	return &desc.OrdersList{
		Orders: ordersDesc,
		Total:  total,
	}, nil
}

func (i *Implementation) convertOrderModelToDesc(orders []pvzmodel.Order) []*desc.Order {
	pbOrders := make([]*desc.Order, 0, len(orders))

	for _, order := range orders {
		pbOrders = append(pbOrders, &desc.Order{
			OrderId:    uint64(order.ID),
			UserId:     uint64(order.UserID),
			ExpiresAt:  timestamppb.New(order.ExpiresAt),
			Status:     i.toProtoOrderStatus(order.Status),
			Package:    parsePackageStrToDesc(order.Package),
			Weight:     float32(order.Weight),
			TotalPrice: float32(order.Price),
		})
	}

	return pbOrders
}
