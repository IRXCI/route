package sqlstore

import (
	"fmt"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
)

// Заглушка
func (s *SQLStore) ScrollOrders(userID int) ([]pvzmodel.Order, error) {
	return nil, fmt.Errorf("use unimplemented scroll-orders")
}
