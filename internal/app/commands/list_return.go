package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	handlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/cobra_handlers"
)

func NewListReturnsCmd(handler *app.PVZHandler) *cobra.Command {
	h := handlers.NewListReturnsHandler(handler.OrderUC)

	cmd := &cobra.Command{
		Use:     "list-returns",
		Short:   "Получить список возвратов.",
		Example: "list-returns [--page <N> --limit <M>]",
		RunE:    h.ListReturns,
	}

	cmd.Flags().Int("page", 0, "Номер страницы")
	cmd.Flags().Int("limit", 0, "Количество возвратов на странице")

	return cmd
}
