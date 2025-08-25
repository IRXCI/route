package usecase

import (
	"context"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service/packaging"
	pvzstore "gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store"
	mycache "gitlab.ozon.dev/r_lion_martinov/homework/pkg/cache"
)

type OrderUseCase interface {
	AcceptOrder(ctx context.Context, order *pvzmodel.Order) (*pvzmodel.Order, error)
	ImportOrders(ctx context.Context, orders []pvzmodel.Order) (int, error)
	ListOrders(ctx context.Context, userID int, inPVZ bool,
		lastN *int, pagination *pvzmodel.Pagination) ([]pvzmodel.Order, int32, error)
	GetOrderHistory(ctx context.Context,
		pagination *pvzmodel.Pagination) ([]pvzmodel.OrderHistory, error)
	ReturnOrder(ctx context.Context, orderID int) error
	ProcessOrders(ctx context.Context, userID int, action string, orderIDs []int) ([]int, []int, error)
	ListReturns(ctx context.Context, pagination *pvzmodel.Pagination) ([]pvzmodel.Order, error)
	GetOrderStatusHistory(ctx context.Context, orderID int) ([]pvzmodel.OrderHistory, error)
}

type ScrollOrdersUseCase interface {
	ScrollOrders(userID int) ([]pvzmodel.Order, error)
}

type orderUseCase struct {
	store    pvzstore.PVZ
	packages *packaging.OrderProcessor
	cache    *mycache.Cache[string, any]
}

func NewOrderUseCase(store pvzstore.PVZ, cache *mycache.Cache[string, any]) *orderUseCase {
	strategy := packaging.NewDefaultComboStrategy()
	validator := packaging.NewComboValidator(strategy)
	packages := packaging.NewOrderProcessor(validator)

	return &orderUseCase{
		store:    store,
		packages: packages,
		cache:    cache,
	}
}
