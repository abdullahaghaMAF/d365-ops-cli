package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	tabFormName string
	tabName     string
)

var formTabCmd = &cobra.Command{
	Use:   "tab",
	Short: "Switch to a tab in an open form",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		if tabFormName == "" || tabName == "" {
			output.Render(types.NewError("form tab", "MISSING_ARGS",
				"--form and --tab are required",
				"Use: d365 form tab --form <name> --tab <tab>"), format)
			return
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "tab",
			Form:   tabFormName,
			Tab:    tabName,
		})
		if err != nil {
			output.Render(types.NewError("form tab", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form tab", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form tab", tabFormName, resp.Data, 0), format)
	},
}

func init() {
	formTabCmd.Flags().StringVar(&tabFormName, "form", "", "Form name")
	formTabCmd.Flags().StringVar(&tabName, "tab", "", "Tab name")
	formCmd.AddCommand(formTabCmd)
}