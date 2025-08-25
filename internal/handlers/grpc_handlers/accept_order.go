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
)

func (i *Implementation) AcceptOrder(ctx context.Context, req *desc.AcceptOrderRequest) (*desc.OrderResponse, error) {
	ctx, span := tracing.Tracer().Start(ctx, "AcceptOrder")
	defer span.End()
	orderID, userID, expiresAt, weight, price := i.convertFields(req)
	packageType := i.parsePackage(req.GetPackage())
	order := i.сreateOrderRequest(orderID, userID, expiresAt, weight, price, packageType)

	orderRes, err := i.uc.AcceptOrder(ctx, order)
	if err != nil {
		return nil, cstmErr.GRPCError(err)
	}

	log.Printf("ORDER_ACCEPTED: %d\nPACKAGE: %s\nTOTAL_PRICE: %.2f\n", orderRes.ID, orderRes.Package, orderRes.Price)

	return &desc.OrderResponse{
		OrderId: uint64(orderRes.ID),
		Status:  desc.OrderStatus_ORDER_STATUS_EXPECTS,
	}, nil
}

func (i *Implementation) parsePackage(req desc.PackageType) string {
	var packageStr string
	switch req {
	case desc.PackageType_PACKAGE_TYPE_UNSPECIFIED:
		packageStr = utils.UnspecifiedPackage
	case desc.PackageType_PACKAGE_TYPE_BAG:
		packageStr = utils.BagPackage
	case desc.PackageType_PACKAGE_TYPE_BOX:
		packageStr = utils.BoxPackage
	case desc.PackageType_PACKAGE_TYPE_TAPE:
		packageStr = utils.FilmPackage
	case desc.PackageType_PACKAGE_TYPE_BAG_TAPE:
		packageStr = utils.BagPlusFilmPackage
	case desc.PackageType_PACKAGE_TYPE_BOX_TAPE:
		packageStr = utils.BoxPlusFilmPackage
	}

	return packageStr
}

func (i *Implementation) convertFields(req *desc.AcceptOrderRequest) (int, int, time.Time, float64, float64) {
	orderID := int(req.OrderId)
	userID := int(req.UserId)
	expiresAt := req.ExpiresAt.AsTime()
	weight := float64(req.Weight)
	price := float64(req.Price)

	return orderID, userID, expiresAt, weight, price
}

func (i *Implementation) сreateOrderRequest(
	orderID, userID int, expiresAt time.Time, weight, basePrice float64, packageType string,
) *pvzmodel.Order {

	now := time.Now()
	return &pvzmodel.Order{
		ID:        orderID,
		UserID:    userID,
		ExpiresAt: expiresAt,
		Status:    utils.StatusExpects,
		Package:   packageType,
		Weight:    weight,
		Price:     basePrice,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
