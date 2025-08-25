package pvzstore

import (
	"context"

	"github.com/google/uuid"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

type PVZ interface {
	ReturnOrder(ctx context.Context, ordID int, userID int) error
	GetOrderHistory(ctx context.Context,
		pagination *pvzmodel.Pagination) ([]pvzmodel.OrderHistory, error)
	ImportOrders(ctx context.Context, orders []pvzmodel.Order) (int, error)
	ListReturns(ctx context.Context, pagination *pvzmodel.Pagination) ([]pvzmodel.Order, error)
	ListOrders(ctx context.Context, userID int, statusFilter *string,
		lastN *int, pagination *pvzmodel.Pagination) ([]pvzmodel.Order, int32, error)
	UpdateOrder(ctx context.Context, order pvzmodel.Order) error
	GetOrderByID(ctx context.Context, id int) (*pvzmodel.Order, error)
	SaveOrder(ctx context.Context, order *pvzmodel.Order) error
	OrderStatusHistory(ctx context.Context, orderID int) ([]pvzmodel.OrderHistory, error)
	ScrollOrders(userID int) ([]pvzmodel.Order, error)
	InsertOutbox(ctx context.Context, event *pvzmodel.Event) error
	LockCreatedOutboxEvents(ctx context.Context, limit int) ([]pvzmodel.Outbox, error)
	UpdateOutboxStatus(ctx context.Context, id uuid.UUID, status string, errMsg *string) error
	IncrementOutboxAttempts(ctx context.Context, id uuid.UUID, errMsg *string) error
	LockProcessingOutboxEvents(ctx context.Context, limit int) ([]pvzmodel.Outbox, error)
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
