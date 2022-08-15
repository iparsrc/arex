package cmd

import (
	"github.com/spf13/cobra"
	"go.uber.org/fx"

	"github.com/parsaakbari1209/arex/service/invoices/pkg/app"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/grpc"
)

var serveGRPCCmd = &cobra.Command{
	Use: "grpc",
	Run: func(cmd *cobra.Command, args []string) {
		fx.New(app.Module, fx.Invoke(grpc.RegisterServer)).Run()
	},
}

func init() {
	serveCmd.AddCommand(serveGRPCCmd)
}
