package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var formCloseCmd = &cobra.Command{
	Use:   "close [form-name]",
	Short: "Close a D365 form session",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		formName := args[0]
		format := GetOutputFormat()

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "close",
			Form:   formName,
		})
		if err != nil {
			output.Render(types.NewError("form close", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form close", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form close", formName, resp.Data, 0), format)
	},
}

func init() {
	formCmd.AddCommand(formCloseCmd)
}