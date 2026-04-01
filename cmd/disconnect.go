package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/config"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var disconnectCmd = &cobra.Command{
	Use:   "disconnect",
	Short: "Disconnect from the current D365 environment",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		cfg, err := config.Load()
		if err != nil {
			output.Render(types.NewError("disconnect", "CONFIG_ERROR", err.Error(), ""), format)
			return
		}

		cfg.Session = config.Session{}

		if err := cfg.Save(); err != nil {
			output.Render(types.NewError("disconnect", "SAVE_ERROR", err.Error(), ""), format)
			return
		}

		output.Render(types.NewSuccess("disconnect", "", map[string]string{
			"status": "disconnected",
		}, 0), format)
	},
}

func init() {
	rootCmd.AddCommand(disconnectCmd)
}