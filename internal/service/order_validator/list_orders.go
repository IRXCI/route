package order_validator

import (
	"strconv"

	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

type ListOrdersValidator struct{}

func NewListOrdersValidator() *ListOrdersValidator {
	return &ListOrdersValidator{}
}

func (v *ListOrdersValidator) ValidateAndConvert(userID string,
	lastN, page, limit int) (int, error) {
	usrID, err := strconv.Atoi(userID)
	if err != nil {
		return 0, cstmErr.ErrValidationFailed
	}

	if lastN < 0 || page < 0 || limit < 0 {
		return 0, cstmErr.ErrValidationFailed
	}

	return usrID, nil
}
