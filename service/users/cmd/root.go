package cmd

import (
	"log"

	"github.com/spf13/cobra"

	"github.com/parsaakbari1209/arex/pkg/meta"
)

var rootCmd = cobra.Command{
	Use:     meta.Name,
	Version: meta.Version,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("failed to execute command: %v", err)
	}
}
