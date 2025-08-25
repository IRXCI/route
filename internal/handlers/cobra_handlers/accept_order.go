package handlers

import (
	"context"
	"fmt"
	"strings"
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service/order_validator"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"

	"github.com/spf13/cobra"
)

type AcceptOrderHandler struct {
	uc        usecase.OrderUseCase
	validator *order_validator.OrderValidator
}

func NewAcceptOrderHandler(uc usecase.OrderUseCase) *AcceptOrderHandler {
	return &AcceptOrderHandler{
		uc:        uc,
		validator: order_validator.NewOrderValidator(),
	}
}

func (h *AcceptOrderHandler) AcceptOrder(cmd *cobra.Command, args []string) error {
	params, err := h.parseParams(cmd)
	if err != nil {
		return err
	}

	order, err := h.uc.AcceptOrder(context.Background(), params)
	if err != nil {
		return err
	}

	fmt.Printf("ORDER_ACCEPTED: %d\nPACKAGE: %s\nTOTAL_PRICE: %.2f\n",
		order.ID, order.Package, order.Price)

	return nil
}

func (h *AcceptOrderHandler) parseParams(cmd *cobra.Command) (*pvzmodel.Order, error) {
	orderID := strings.TrimSpace(cmd.Flag("order-id").Value.String())
	userID := strings.TrimSpace(cmd.Flag("user-id").Value.String())
	expiresStr := strings.TrimSpace(cmd.Flag("expires").Value.String())
	weight := strings.TrimSpace(cmd.Flag("weight").Value.String())
	price := strings.TrimSpace(cmd.Flag("price").Value.String())
	packages := strings.TrimSpace(cmd.Flag("package").Value.String())

	h.setFlags(cmd)

	orderId, userId, time, wght, pric, err := h.validator.ValidateFields(orderID, userID, expiresStr, weight, price)
	if err != nil {
		return &pvzmodel.Order{}, err
	}

	order := h.сreateOrderRequest(orderId, userId, time, wght, pric, packages)

	return order, nil
}

func (h *AcceptOrderHandler) сreateOrderRequest(
	orderID, userID int, expiresAt time.Time, weight, basePrice float64, packageType string,
) *pvzmodel.Order {

	now := time.Now()
	return &pvzmodel.Order{
		ID:        orderID,
		UserID:    userID,
		ExpiresAt: expiresAt,
		Status:    utils.StatusExpects,
		Package:   packageType,
		Weight:    weight,
		Price:     basePrice,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
