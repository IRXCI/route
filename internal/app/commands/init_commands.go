package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/app"
)

func NewRootCommand(cmdSet *Commands) *cobra.Command {
	rootCmd := &cobra.Command{
		Run: func(cmd *cobra.Command, args []string) {},
	}

	rootCmd.AddCommand(cmdSet.GetAll()...)
	rootCmd.DisableFlagParsing = true
	rootCmd.SilenceUsage = true
	rootCmd.SilenceErrors = true

	return rootCmd
}

type Commands struct {
	Help          *cobra.Command
	AcceptOrder   *cobra.Command
	ReturnOrder   *cobra.Command
	ProcessOrders *cobra.Command
	ListOrders    *cobra.Command
	ListReturns   *cobra.Command
	OrderHistory  *cobra.Command
	ImportOrders  *cobra.Command
	ScrollOrders  *cobra.Command
}

func InitCommands(handler *app.PVZHandler) *Commands {
	return &Commands{
		AcceptOrder:   NewAcceptOrderCmd(handler),
		ReturnOrder:   NewReturnOrderCmd(handler),
		ProcessOrders: NewProcessOrdersCmd(handler),
		ListOrders:    NewListOrdersCmd(handler),
		ListReturns:   NewListReturnsCmd(handler),
		OrderHistory:  NewOrderHistoryCmd(handler),
		ImportOrders:  NewImportOrdersCmd(handler),
		ScrollOrders:  NewScrollOrdersCmd(handler),
	}
}

func (c *Commands) GetAll() []*cobra.Command {
	return []*cobra.Command{
		c.Help,
		c.AcceptOrder,
		c.ReturnOrder,
		c.ProcessOrders,
		c.ListOrders,
		c.ListReturns,
		c.OrderHistory,
		c.ImportOrders,
		c.ScrollOrders,
	}
}
