package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	handlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/cobra_handlers"
)

func NewProcessOrdersCmd(handler *app.PVZHandler) *cobra.Command {
	h := handlers.NewProcessOrdersHandler(handler.OrderUC)

	cmd := &cobra.Command{
		Use:     "process-orders",
		Short:   "Выдать заказы или принять возврат клиента.",
		Example: "process-orders --user-id <id> --action <issue|return> --order-ids <id1,id2,...>",
		RunE:    h.ProcessOrders,
	}

	cmd.Flags().String("user-id", "", "ID пользователя")
	cmd.Flags().String("action", "", "Действие: issue (выдать) или return (принять возврат)")
	cmd.Flags().String("order-ids", "", "Список ID заказов через запятую")

	return cmd
}
