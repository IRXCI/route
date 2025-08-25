package handlers

import (
	"context"
	"fmt"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service/order_validator"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"

	"github.com/spf13/cobra"
)

type ImportOrdersHandler struct {
	uc        usecase.OrderUseCase
	validator *order_validator.ImportOrderValidator
}

func NewImportOrdersHandler(uc usecase.OrderUseCase) *ImportOrdersHandler {
	return &ImportOrdersHandler{
		uc:        uc,
		validator: order_validator.NewImportOrderValidator(),
	}
}

func (h *ImportOrdersHandler) ImportOrders(cmd *cobra.Command, args []string) error {
	if err := utils.ValidateFlags(cmd, []string{"file"}); err != nil {
		return err
	}

	path := cmd.Flag("file").Value.String()
	orders, err := h.validator.ValidateAndConvert(path)
	if err != nil {
		return err
	}

	count, err := h.uc.ImportOrders(context.Background(), orders)
	if err != nil {
		return err
	}

	fmt.Printf("IMPORTED: %d\n", count)
	return nil
}
