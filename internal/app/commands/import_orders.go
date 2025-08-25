package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	handlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/cobra_handlers"
)

func NewImportOrdersCmd(handler *app.PVZHandler) *cobra.Command {
	h := handlers.NewImportOrdersHandler(handler.OrderUC)

	cmd := &cobra.Command{
		Use:     "import-orders",
		Short:   "Импорт заказов из JSON-файла.",
		Example: "import-orders --file <path>",
		RunE:    h.ImportOrders,
	}

	cmd.Flags().String("file", "", "Путь к JSON-файлу")

	return cmd
}
