package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	handlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/cobra_handlers"
)

func NewOrderHistoryCmd(handler *app.PVZHandler) *cobra.Command {
	h := handlers.NewOrderHistoryHandler(handler.OrderUC)

	cmd := &cobra.Command{
		Use:     "order-history",
		Short:   "Получить историю изменения заказов.",
		Example: "order-history",
		RunE:    h.OrderHistory,
	}

	return cmd
}
