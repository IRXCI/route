package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
)

type ListReturnsHandler struct {
	uc usecase.OrderUseCase
}

func NewListReturnsHandler(uc usecase.OrderUseCase) *ListReturnsHandler {
	return &ListReturnsHandler{uc: uc}
}

func (h *ListReturnsHandler) ListReturns(cmd *cobra.Command, args []string) error {
	page, _ := cmd.Flags().GetInt("page")
	limit, _ := cmd.Flags().GetInt("limit")

	if limit <= 0 {
		limit = 10
	}

	var pagination *pvzmodel.Pagination
	if page >= 0 && limit > 0 {
		pagination = &pvzmodel.Pagination{
			Page:        uint32(page),
			CountOnPage: uint32(limit),
		}
	}

	returns, err := h.uc.ListReturns(context.Background(), pagination)
	if err != nil {
		return err
	}

	for _, ret := range returns {
		fmt.Printf("RETURN: %v %v %s\n",
			ret.ID,
			ret.UserID,
			ret.ReturnedAt.Format(time.DateTime))
	}
	fmt.Printf("TOTAL: %d\n", len(returns))

	return nil
}
