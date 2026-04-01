package cmd

import (
	"github.com/spf13/cobra"
)

var formCmd = &cobra.Command{
	Use:   "form",
	Short: "Stateful form automation via the daemon",
}

func init() {
	rootCmd.AddCommand(formCmd)
}