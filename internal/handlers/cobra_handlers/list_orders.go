package handlers

import (
	"context"
	"fmt"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service/order_validator"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"

	"github.com/spf13/cobra"
)

type ListOrdersHandler struct {
	uc        usecase.OrderUseCase
	validator *order_validator.ListOrdersValidator
}

func NewListOrdersHandler(uc usecase.OrderUseCase) *ListOrdersHandler {
	return &ListOrdersHandler{
		uc:        uc,
		validator: order_validator.NewListOrdersValidator(),
	}
}

func (h *ListOrdersHandler) ListOrders(cmd *cobra.Command, args []string) error {
	if err := utils.ValidateFlags(cmd, []string{"user-id"}); err != nil {
		return err
	}

	userID := cmd.Flag("user-id").Value.String()
	inPVZ, _ := cmd.Flags().GetBool("in-pvz")
	lastN, _ := cmd.Flags().GetInt("last")
	page, _ := cmd.Flags().GetInt("page")
	limit, _ := cmd.Flags().GetInt("limit")

	h.setFlags(cmd)

	usrID, err := h.validator.ValidateAndConvert(userID, lastN, page, limit)
	if err != nil {
		return err
	}
	pagination := &pvzmodel.Pagination{
		Page:        uint32(page),
		CountOnPage: uint32(limit),
	}

	var lastNPtr *int
	if cmd.Flags().Changed("last") {
		lastNPtr = &lastN
	}

	orders, total, err := h.uc.ListOrders(context.Background(), usrID, inPVZ, lastNPtr, pagination)
	if err != nil {
		return err
	}

	for _, order := range orders {
		fmt.Print(utils.FormatOrder(order))
	}
	fmt.Printf("TOTAL: %d\n", total)

	return nil
}
