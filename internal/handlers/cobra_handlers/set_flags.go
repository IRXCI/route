package handlers

import "github.com/spf13/cobra"

func (h *AcceptOrderHandler) setFlags(cmd *cobra.Command) {
	cmd.Flags().Set("order-id", "")
	cmd.Flags().Set("user-id", "")
	cmd.Flags().Set("expires", "")
	cmd.Flags().Set("weight", "0")
	cmd.Flags().Set("price", "0")
	cmd.Flags().Set("package", "")
}

func (h *ListOrdersHandler) setFlags(cmd *cobra.Command) {
	cmd.Flags().Set("user-id", "")
	cmd.Flags().Set("in-pvz", "false")
	cmd.Flags().Set("last", "0")
	cmd.Flags().Set("page", "0")
	cmd.Flags().Set("limit", "0")
}
