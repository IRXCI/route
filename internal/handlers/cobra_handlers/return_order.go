package handlers

import (
	"context"
	"fmt"
	"strconv"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"

	"github.com/spf13/cobra"
)

type ReturnOrderHandler struct {
	uc usecase.OrderUseCase
}

func NewReturnOrderHandler(uc usecase.OrderUseCase) *ReturnOrderHandler {
	return &ReturnOrderHandler{uc: uc}
}

func (h *ReturnOrderHandler) ReturnOrder(cmd *cobra.Command, args []string) error {
	if err := utils.ValidateFlags(cmd, []string{"order-id"}); err != nil {
		return err
	}

	orderIDStr := cmd.Flag("order-id").Value.String()
	ordID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		return cstmErr.ErrValidationFailed
	}

	if err := h.uc.ReturnOrder(context.Background(), ordID); err != nil {
		return err
	}

	fmt.Printf("ORDER RETURNED: %s\n", orderIDStr)
	return nil
}
