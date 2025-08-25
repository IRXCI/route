package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
)

type OrderHistoryHandler struct {
	uc usecase.OrderUseCase
}

func NewOrderHistoryHandler(uc usecase.OrderUseCase) *OrderHistoryHandler {
	return &OrderHistoryHandler{uc: uc}
}

func (h *OrderHistoryHandler) OrderHistory(cmd *cobra.Command, args []string) error {
	history, err := h.uc.GetOrderHistory(context.Background(), nil)
	if err != nil {
		return err
	}

	for _, entry := range history {
		fmt.Printf("HISTORY:  %v %v %s\n",
			entry.OrderID,
			entry.Status,
			entry.Timestamp.Format(time.DateOnly))
	}
	return nil
}
