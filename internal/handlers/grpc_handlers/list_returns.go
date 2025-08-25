package grpchandlers

import (
	"context"
	"log"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
	"gitlab.ozon.dev/r_lion_martinov/homework/pkg/tracing"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) ListReturns(ctx context.Context, req *desc.ListReturnsRequest) (*desc.ReturnsList, error) {
	ctx, span := tracing.Tracer().Start(ctx, "ListReturns")
	defer span.End()

	pagination := &pvzmodel.Pagination{
		Page:        req.GetPagination().GetPage(),
		CountOnPage: req.GetPagination().GetCountOnPage(),
	}

	returns, err := i.uc.ListReturns(ctx, pagination)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	for _, ret := range returns {
		log.Printf("RETURN: %v %v",
			ret.ID,
			ret.UserID)
	}

	log.Printf("TOTAL: %v", len(returns))

	return &desc.ReturnsList{
		Returns: i.convertOrderModelToDesc(returns),
	}, nil
}

func (i *Implementation) toPagination(req *desc.Pagination) (*pvzmodel.Pagination, error) {
	if req == nil {
		return &pvzmodel.Pagination{
			Page:        1,
			CountOnPage: 10,
		}, nil
	}

	if req.Page == 0 {
		return nil, cstmErr.ErrValidationFailed
	}

	if req.CountOnPage == 0 {
		return &pvzmodel.Pagination{
			Page:        req.GetPage(),
			CountOnPage: 10,
		}, nil
	}

	return &pvzmodel.Pagination{
		Page:        req.GetPage(),
		CountOnPage: req.GetCountOnPage(),
	}, nil
}

func parsePackageStrToDesc(req string) *desc.PackageType {
	var packages desc.PackageType
	switch req {
	case "":
		packages = desc.PackageType_PACKAGE_TYPE_UNSPECIFIED
	case "bag":
		packages = desc.PackageType_PACKAGE_TYPE_BAG
	case "box":
		packages = desc.PackageType_PACKAGE_TYPE_BOX
	case "film":
		packages = desc.PackageType_PACKAGE_TYPE_TAPE
	case "bag+film":
		packages = desc.PackageType_PACKAGE_TYPE_BAG_TAPE
	case "box+film":
		packages = desc.PackageType_PACKAGE_TYPE_BOX_TAPE
	}

	return &packages
}
