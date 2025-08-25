package order_validator

import (
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

func ValidateForIssue(order *pvzmodel.Order) error {
	if order.Status != utils.StatusExpects {
		return cstmErr.ErrStorageExpired
	}
	if time.Now().After(order.ExpiresAt) {
		return cstmErr.ErrStorageExpired
	}
	return nil
}

func ValidateForReturn(order *pvzmodel.Order) error {
	if order.Status != utils.StatusAccepted || order.Status == utils.StatusReturned {
		return cstmErr.ErrValidationFailed
	}
	if time.Since(*order.IssuedAt) > utils.CanBeReturn {
		return cstmErr.ErrValidationFailed
	}
	return nil
}
