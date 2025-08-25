package handlers

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"

	"github.com/spf13/cobra"
)

type ProcessOrdersHandler struct {
	uc usecase.OrderUseCase
}

func NewProcessOrdersHandler(uc usecase.OrderUseCase) *ProcessOrdersHandler {
	return &ProcessOrdersHandler{uc: uc}
}

func (h *ProcessOrdersHandler) ProcessOrders(cmd *cobra.Command, args []string) error {
	if err := utils.ValidateFlags(cmd, []string{"user-id", "action", "order-ids"}); err != nil {
		return err
	}

	userID := cmd.Flag("user-id").Value.String()
	action := cmd.Flag("action").Value.String()
	orderIDsStr := cmd.Flag("order-ids").Value.String()
	orderIDs := strings.Split(orderIDsStr, ",")

	usrID, err := strconv.Atoi(userID)
	if err != nil {
		return cstmErr.ErrValidationFailed
	}

	var ordID []int
	for _, id := range orderIDs {
		val, err := strconv.Atoi(id)
		if err != nil {
			return cstmErr.ErrValidationFailed
		} else {
			ordID = append(ordID, val)
		}
	}

	success, errors, err := h.uc.ProcessOrders(context.Background(), usrID, action, ordID)
	if err != nil {
		return err
	}

	for _, id := range success {
		fmt.Printf("PROCESSED: %v\n", id)
	}

	for _, id := range errors {
		fmt.Printf("ERRORS: %v\n", id)
	}

	return nil
}
