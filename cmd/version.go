package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var Version = "0.1.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the CLI version",
	Run: func(cmd *cobra.Command, args []string) {
		resp := types.NewSuccess("version", "", map[string]string{
			"version": Version,
			"build":   "dev",
		}, 0)
		output.Render(resp, GetOutputFormat())
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
