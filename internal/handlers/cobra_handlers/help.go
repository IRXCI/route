package handlers

import (
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"

	"github.com/spf13/cobra"
)

type HelpHandler struct {
	*app.PVZHandler
}

func NewHelpHandler(handler *app.PVZHandler) *HelpHandler {
	return &HelpHandler{PVZHandler: handler}
}

func (h *HelpHandler) ViewCommand(cmd *cobra.Command, args []string) {
	cmd.Root().Usage()
}
