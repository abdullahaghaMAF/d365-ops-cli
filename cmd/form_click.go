package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	clickFormName   string
	clickButtonName string
)

var formClickCmd = &cobra.Command{
	Use:   "click",
	Short: "Click a button in an open form",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		if clickFormName == "" || clickButtonName == "" {
			output.Render(types.NewError("form click", "MISSING_ARGS",
				"--form and --button are required",
				"Use: d365 form click --form <name> --button <button>"), format)
			return
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "click",
			Form:   clickFormName,
			Button: clickButtonName,
		})
		if err != nil {
			output.Render(types.NewError("form click", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form click", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form click", clickFormName, resp.Data, 0), format)
	},
}

func init() {
	formClickCmd.Flags().StringVar(&clickFormName, "form", "", "Form name")
	formClickCmd.Flags().StringVar(&clickButtonName, "button", "", "Button name")
	formCmd.AddCommand(formClickCmd)
}