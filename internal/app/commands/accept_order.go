package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	handlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/cobra_handlers"
)

func NewAcceptOrderCmd(handler *app.PVZHandler) *cobra.Command {
	h := handlers.NewAcceptOrderHandler(handler.OrderUC)

	cmd := &cobra.Command{
		Use:     "accept-order",
		Short:   "Принять заказ от курьера.",
		Example: "accept-order --order-id <id> --user-id <id> --expires <yyyy-mm-dd> --weight <float> --price <float> [--package <bag|box|film|bag+film|box+film>]",
		RunE:    h.AcceptOrder,
	}

	cmd.Flags().String("order-id", "", "ID заказа")
	cmd.Flags().String("user-id", "", "ID пользователя")
	cmd.Flags().String("expires", "", "Дата истечения срока (формат YYYY-MM-DD)")
	cmd.Flags().Float64("weight", 0, "Вес")
	cmd.Flags().Float64("price", 0, "Цена")
	cmd.Flags().String("package", "", "Упаковка")

	return cmd
}
