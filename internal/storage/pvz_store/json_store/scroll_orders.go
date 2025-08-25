package jsonstore

import (
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

func (s *JSONStore) ScrollOrders(userID int) ([]pvzmodel.Order, error) {
	var orders []pvzmodel.Order
	for _, order := range s.data.Orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	return orders, nil
}
