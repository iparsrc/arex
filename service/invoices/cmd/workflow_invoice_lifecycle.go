package cmd

import (
	"github.com/spf13/cobra"
)

var workflowInvoiceLifecycleCmd = &cobra.Command{
	Use: "invoice-lifecycle",
}

func init() {
	workflowCmd.AddCommand(workflowInvoiceLifecycleCmd)
}
