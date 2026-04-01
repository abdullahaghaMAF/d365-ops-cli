package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/config"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var companyCmd = &cobra.Command{
	Use:   "company [company-id]",
	Short: "Get or set the active D365 company/legal entity",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		cfg, err := config.Load()
		if err != nil {
			output.Render(types.NewError("company", "CONFIG_ERROR", err.Error(), ""), format)
			return
		}

		// If no arg, show current company
		if len(args) == 0 {
			current := cfg.Session.Company
			if current == "" {
				current = "(not set)"
			}
			output.Render(types.NewSuccess("company", "", map[string]string{
				"company": current,
			}, 0), format)
			return
		}

		// Set company
		cfg.Session.Company = args[0]
		if err := cfg.Save(); err != nil {
			output.Render(types.NewError("company", "SAVE_ERROR", err.Error(), ""), format)
			return
		}

		output.Render(types.NewSuccess("company", "", map[string]string{
			"company": args[0],
			"status":  "updated",
		}, 0), format)
	},
}

func init() {
	rootCmd.AddCommand(companyCmd)
}