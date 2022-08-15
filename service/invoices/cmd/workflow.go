package cmd

import "github.com/spf13/cobra"

var workflowCmd = &cobra.Command{
	Use: "workflow",
}

func init() {
	rootCmd.AddCommand(workflowCmd)
}
