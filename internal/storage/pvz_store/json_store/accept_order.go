package jsonstore

import (
	"context"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *JSONStore) GetOrderByID(ctx context.Context, id int) (*pvzmodel.Order, error) {
	for _, order := range s.data.Orders {
		if order.ID == id {
			return &order, nil
		}
	}
	return nil, cstmErr.ErrOrderNotFound
}

func (s *JSONStore) SaveOrder(ctx context.Context, order *pvzmodel.Order) error {
	s.data.Orders = append(s.data.Orders, *order)
	s.data.History = append(s.data.History, pvzmodel.OrderHistory{
		OrderID:   order.ID,
		Status:    order.Status,
		Timestamp: order.CreatedAt,
	})

	return s.save()
}
