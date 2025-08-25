package grpchandlers

import (
	"context"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Implementation struct {
	desc.UnimplementedOrdersServiceServer
	uc usecase.OrderUseCase
}

func New(uc usecase.OrderUseCase) *Implementation {
	return &Implementation{
		uc: uc,
	}
}

func (i *Implementation) SetWorkerCount(ctx context.Context, req *desc.SetWorkerCountRequest) (*desc.SetWorkerCountResponse, error) {
	count := int(req.GetCount())
	if count <= 0 {
		return nil, status.Error(codes.InvalidArgument, "worker count must be positive")
	}

	app.SetWorkerCount(count)
	return &desc.SetWorkerCountResponse{Count: int32(app.GetWorkerCount())}, nil
}
