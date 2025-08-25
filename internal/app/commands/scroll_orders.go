package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	handlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/cobra_handlers"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/usecase"
)

func NewScrollOrdersCmd(handler *app.PVZHandler) *cobra.Command {
	h := handlers.NewScrollOrdersHandler(handler.OrderUC.(usecase.ScrollOrdersUseCase))

	cmd := &cobra.Command{
		Use:     "scroll-orders",
		Short:   "Получить список заказов по принципу бесконечной прокрутки.",
		Example: "scroll-orders --user-id <id> [--limit <N>]",
		Run:     h.ScrollOrders,
	}

	cmd.Flags().String("user-id", "", "ID пользователя")
	cmd.Flags().Int("limit", 10, "Количество заказов для отображения")

	return cmd
}
