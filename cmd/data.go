package cmd

import (
	"github.com/spf13/cobra"
)

var dataCmd = &cobra.Command{
	Use:   "data",
	Short: "OData CRUD operations on D365 entities",
}

func init() {
	rootCmd.AddCommand(dataCmd)
}