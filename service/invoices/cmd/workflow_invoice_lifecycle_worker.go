package cmd

import (
	"github.com/spf13/cobra"
	"go.uber.org/fx"

	"github.com/parsaakbari1209/arex/service/invoices/pkg/app"
	invoicelifecycle "github.com/parsaakbari1209/arex/service/invoices/pkg/workflow/invoice-lifecycle"
)

var workflowInvoiceLifecycleWorkerCmd = &cobra.Command{
	Use: "worker",
	Run: func(cmd *cobra.Command, args []string) {
		fx.New(app.Module, invoicelifecycle.Worker).Run()
	},
}

func init() {
	workflowInvoiceLifecycleCmd.AddCommand(workflowInvoiceLifecycleWorkerCmd)
}
