package cmd

import (
	"github.com/spf13/cobra"
)

var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Discover and invoke D365 actions and functions",
}

func init() {
	rootCmd.AddCommand(apiCmd)
}