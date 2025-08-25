package jsonstore

import (
	"context"
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func (s *JSONStore) ReturnOrder(ctx context.Context, ordID int, userID int) error {
	now := time.Now()
	var orderFound bool

	for i, o := range s.data.Orders {
		if o.ID == ordID {
			s.data.Orders[i].Status = utils.StatusDeleted
			s.data.Orders[i].ReturnedAt = &now
			s.data.Orders[i].UpdatedAt = now
			orderFound = true
			break
		}
	}

	if !orderFound {
		return cstmErr.ErrOrderNotFound
	}

	s.data.History = append(s.data.History, pvzmodel.OrderHistory{
		OrderID:   ordID,
		Status:    utils.StatusDeleted,
		Timestamp: now,
	})

	s.data.Returns = append(s.data.Returns, pvzmodel.Return{
		OrderID:    ordID,
		UserID:     userID,
		ReturnedAt: now,
	})

	return s.save()
}
