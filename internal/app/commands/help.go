package commands

import (
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
	handlers "gitlab.ozon.dev/r_lion_martinov/homework/internal/handlers/cobra_handlers"

	"github.com/spf13/cobra"
)

func NewHelpCmd(pvzHandler *app.PVZHandler) *cobra.Command {
	handler := handlers.NewHelpHandler(pvzHandler)

	cmd := &cobra.Command{
		Use:   "help",
		Short: "Показать список доступных команд.",
		Run:   handler.ViewCommand,
	}
	return cmd
}
