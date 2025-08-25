package jsonstore

import (
	"context"
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *JSONStore) GetOrder(ctx context.Context, orderID int) (*pvzmodel.Order, error) {
	for _, o := range s.data.Orders {
		if o.ID == orderID {
			return &o, nil
		}
	}
	return nil, cstmErr.ErrOrderNotFound
}

func (s *JSONStore) UpdateOrder(ctx context.Context, order pvzmodel.Order) error {
	for i, o := range s.data.Orders {
		if o.ID == order.ID {
			s.data.Orders[i] = order
			return s.save()
		}
	}
	return cstmErr.ErrOrderNotFound
}

func (s *JSONStore) AddReturn(ctx context.Context, orderID, userID int) error {
	now := time.Now()
	s.data.Returns = append(s.data.Returns, pvzmodel.Return{
		OrderID:    orderID,
		UserID:     userID,
		ReturnedAt: now,
	})
	s.data.History = append(s.data.History, pvzmodel.OrderHistory{
		OrderID:   orderID,
		Status:    utils.StatusReturned,
		Timestamp: now,
	})

	return s.save()
}

func (s *JSONStore) AddHistory(ctx context.Context, order *pvzmodel.Order, status string) error {
	now := time.Now()
	s.data.History = append(s.data.History, pvzmodel.OrderHistory{
		OrderID:   order.ID,
		Status:    status,
		Timestamp: now,
	})

	return s.save()
}
