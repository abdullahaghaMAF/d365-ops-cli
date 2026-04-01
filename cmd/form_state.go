package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var formStateCmd = &cobra.Command{
	Use:   "state [form-name]",
	Short: "Get the current state of a form session",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		formName := ""
		if len(args) > 0 {
			formName = args[0]
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "state",
			Form:   formName,
		})
		if err != nil {
			output.Render(types.NewError("form state", "REQUEST_ERROR", err.Error(), "Is the daemon running?"), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form state", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form state", formName, resp.Data, 0), format)
	},
}

func init() {
	formCmd.AddCommand(formStateCmd)
}