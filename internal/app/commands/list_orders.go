package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	handlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/cobra_handlers"
)

func NewListOrdersCmd(handler *app.PVZHandler) *cobra.Command {
	h := handlers.NewListOrdersHandler(handler.OrderUC)

	cmd := &cobra.Command{
		Use:     "list-orders",
		Short:   "Получить список заказов.",
		Example: "list-orders --user-id <id> [--in-pvz] [--last <N>] [--page <N> --limit <M>]",
		RunE:    h.ListOrders,
	}

	cmd.Flags().String("user-id", "", "ID пользователя")
	cmd.Flags().Bool("in-pvz", false, "Показать только заказы в ПВЗ")
	cmd.Flags().Int("last", 0, "Показать последние N заказов")
	cmd.Flags().Int("page", 0, "Номер страницы")
	cmd.Flags().Int("limit", 0, "Количество заказов на странице")

	return cmd
}
