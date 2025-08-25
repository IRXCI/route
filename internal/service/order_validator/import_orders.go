package order_validator

import (
	"encoding/json"
	"os"
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
	desc "gitlab.ozon.dev/r_lion_martinov/homework/pkg/pvz"
)

type ImportOrderValidator struct{}

func NewImportOrderValidator() *ImportOrderValidator {
	return &ImportOrderValidator{}
}

func (v *ImportOrderValidator) ValidateAndConvert(path string) ([]pvzmodel.Order, error) {
	fileData, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var orders []pvzmodel.Order
	if err := json.Unmarshal(fileData, &orders); err != nil {
		return nil, cstmErr.ErrValidationFailed
	}

	if len(orders) == 0 {
		return nil, cstmErr.ErrValidationFailed
	}

	now := time.Now()
	validatedOrders := make([]pvzmodel.Order, 0, len(orders))
	existingIDs := make(map[int]bool)

	for _, order := range orders {
		if order.ExpiresAt.IsZero() {
			return nil, cstmErr.ErrValidationFailed
		}

		if existingIDs[order.ID] {
			return nil, cstmErr.ErrOrderAlreadyExists
		}

		if order.ExpiresAt.Before(now) {
			return nil, cstmErr.ErrStorageExpired
		}

		newOrder := pvzmodel.Order{
			ID:        order.ID,
			UserID:    order.UserID,
			ExpiresAt: order.ExpiresAt,
			Status:    utils.StatusExpects,
			CreatedAt: now,
			UpdatedAt: now,
		}

		validatedOrders = append(validatedOrders, newOrder)
		existingIDs[order.ID] = true
	}

	return validatedOrders, nil
}

func (v *OrderValidator) ValidateImportRequest(req *desc.ImportOrdersRequest) error {
	if len(req.Orders) == 0 {
		return cstmErr.ErrValidationFailed
	}

	ids := make(map[uint64]bool)
	for _, order := range req.Orders {
		if order.OrderId == 0 || order.UserId == 0 || order.ExpiresAt == nil {
			return cstmErr.ErrValidationFailed
		}

		if ids[order.OrderId] {
			return cstmErr.ErrOrderAlreadyExists
		}
		ids[order.OrderId] = true
	}

	return nil
}
