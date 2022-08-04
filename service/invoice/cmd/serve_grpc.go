package cmd

import "github.com/spf13/cobra"

var serveGRPCCmd = &cobra.Command{
	Use: "grpc",
}

func init() {
	serveCmd.AddCommand(serveGRPCCmd)
}
