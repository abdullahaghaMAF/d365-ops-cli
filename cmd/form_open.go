package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var formOpenCmd = &cobra.Command{
	Use:   "open [form-name]",
	Short: "Open a D365 form session",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		formName := args[0]
		format := GetOutputFormat()

		client := daemon.NewClient()
		if err := client.EnsureRunning(); err != nil {
			output.Render(types.NewError("form open", "DAEMON_ERROR", err.Error(), "Try: d365 daemon start"), format)
			return
		}

		data := make(map[string]interface{})
		if c := GetCompany(); c != "" {
			data["company"] = c
		}

		resp, err := client.Send(daemon.DaemonRequest{
			Action: "open",
			Form:   formName,
			Data:   data,
		})
		if err != nil {
			output.Render(types.NewError("form open", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form open", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form open", formName, resp.Data, 0), format)
	},
}

func init() {
	formCmd.AddCommand(formOpenCmd)
}