package order_validator

import (
	"strconv"

	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

type ScrollOrdersValidator struct{}

func NewScrollOrdersValidator() *ScrollOrdersValidator {
	return &ScrollOrdersValidator{}
}

func (p *ScrollOrdersValidator) ValidateAndConvert(userID string) (int, error) {
	usrID, err := strconv.Atoi(userID)
	if err != nil {
		return 0, cstmErr.ErrValidationFailed

	}

	return usrID, nil
}
