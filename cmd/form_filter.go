package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	filterFormName string
	filterExpr     string
)

var formFilterCmd = &cobra.Command{
	Use:   "filter",
	Short: "Apply a filter to an open form",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		if filterFormName == "" || filterExpr == "" {
			output.Render(types.NewError("form filter", "MISSING_ARGS",
				"--form and --expr are required",
				"Use: d365 form filter --form <name> --expr <filter>"), format)
			return
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "filter",
			Form:   filterFormName,
			Filter: filterExpr,
		})
		if err != nil {
			output.Render(types.NewError("form filter", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form filter", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form filter", filterFormName, resp.Data, 0), format)
	},
}

func init() {
	formFilterCmd.Flags().StringVar(&filterFormName, "form", "", "Form name")
	formFilterCmd.Flags().StringVar(&filterExpr, "expr", "", "Filter expression")
	formCmd.AddCommand(formFilterCmd)
}