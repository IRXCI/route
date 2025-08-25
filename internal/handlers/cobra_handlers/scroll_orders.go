package handlers

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/service/order_validator"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

type ScrollOrdersHandler struct {
	uc        usecase.ScrollOrdersUseCase
	validator *order_validator.ScrollOrdersValidator
}

func NewScrollOrdersHandler(uc usecase.ScrollOrdersUseCase) *ScrollOrdersHandler {
	return &ScrollOrdersHandler{
		uc:        uc,
		validator: order_validator.NewScrollOrdersValidator(),
	}
}

func (h *ScrollOrdersHandler) ScrollOrders(cmd *cobra.Command, args []string) {
	userID, _ := cmd.Flags().GetString("user-id")
	limit, _ := cmd.Flags().GetInt("limit")

	if limit <= 0 {
		limit = 20
	}

	usrID, err := h.validator.ValidateAndConvert(userID)
	if err != nil {
		return
	}

	orders, _ := h.uc.ScrollOrders(usrID)

	filteredOrder := h.filterAndSort(orders, usrID)

	h.handleScrolling(filteredOrder, limit)
}

func (h *ScrollOrdersHandler) filterAndSort(orders []pvzmodel.Order, userID int) []pvzmodel.Order {
	var filtered []pvzmodel.Order
	for _, order := range orders {
		if order.UserID == userID && order.Status == utils.StatusAccepted {
			filtered = append(filtered, order)
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
	})

	return filtered
}

func (h *ScrollOrdersHandler) handleScrolling(orders []pvzmodel.Order, limit int) {
	scanner := bufio.NewScanner(os.Stdin)
	lastPosition := 0
	hasMore := len(orders) > 0

	for hasMore {
		endPosition := lastPosition + limit
		if endPosition > len(orders) {
			endPosition = len(orders)
		}

		batch := orders[lastPosition:endPosition]
		for _, order := range batch {
			fmt.Print(utils.FormatOrder(order))
		}

		lastPosition = endPosition
		hasMore = lastPosition < len(orders)

		if hasMore {
			fmt.Printf("NEXT: %v\n", batch[len(batch)-1].ID)
		} else {
			fmt.Println("No more orders")
			return
		}

		for {
			fmt.Print("> ")
			scanner.Scan()
			input := strings.TrimSpace(scanner.Text())

			if input == "exit" {
				return
			} else if input == "next" {
				break
			} else {
				fmt.Printf("%s\n", cstmErr.FormatError(cstmErr.ErrValidationFailed))
				continue
			}
		}
	}
}
