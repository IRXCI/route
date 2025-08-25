package order_validator

import (
	"strconv"
	"time"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service/packaging"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

type OrderValidator struct {
	packageProcessor *packaging.OrderProcessor
}

func NewOrderValidator() *OrderValidator {
	strategy := packaging.NewDefaultComboStrategy()
	validator := packaging.NewComboValidator(strategy)
	processor := packaging.NewOrderProcessor(validator)
	return &OrderValidator{packageProcessor: processor}
}

func (v *OrderValidator) ValidateFields(
	orderIDStr, userIDStr, expiresStr, weightStr, priceStr string,
) (int, int, time.Time, float64, float64, error) {
	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		return 0, 0, time.Time{}, 0, 0, cstmErr.ErrValidationFailed
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return 0, 0, time.Time{}, 0, 0, cstmErr.ErrValidationFailed
	}

	expiresAt, err := time.Parse(time.DateOnly, expiresStr)
	if err != nil {
		return 0, 0, time.Time{}, 0, 0, cstmErr.ErrValidationFailed
	}

	if expiresAt.Before(time.Now()) {
		return 0, 0, time.Time{}, 0, 0, cstmErr.ErrValidationFailed
	}

	weight, err := strconv.ParseFloat(weightStr, 64)
	if err != nil || weight <= 0 {
		return 0, 0, time.Time{}, 0, 0, cstmErr.ErrValidationFailed
	}

	basePrice, err := strconv.ParseFloat(priceStr, 64)
	if err != nil || basePrice <= 0 {
		return 0, 0, time.Time{}, 0, 0, cstmErr.ErrValidationFailed
	}

	return orderID, userID, expiresAt, weight, basePrice, nil
}
