package order_validator

import (
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func ValidateOrderForReturn(order *pvzmodel.Order) error {
	if order.Status == utils.StatusAccepted {
		return cstmErr.ErrStorageExpired
	}
	if order.ExpiresAt.Before(time.Now()) {
		return cstmErr.ErrStorageExpired
	}

	return nil
}
