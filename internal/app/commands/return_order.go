package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	handlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/cobra_handlers"
)

func NewReturnOrderCmd(handler *app.PVZHandler) *cobra.Command {
	h := handlers.NewReturnOrderHandler(handler.OrderUC)

	cmd := &cobra.Command{
		Use:     "return-order",
		Short:   "Вернуть заказ курьеру.",
		Example: "return-order --order-id <id>",
		RunE:    h.ReturnOrder,
	}

	cmd.Flags().String("order-id", "", "ID заказа")

	return cmd
}
