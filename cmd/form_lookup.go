package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	lookupFormName  string
	lookupFieldName string
)

var formLookupCmd = &cobra.Command{
	Use:   "lookup",
	Short: "Trigger a lookup on a field in an open form",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		if lookupFormName == "" || lookupFieldName == "" {
			output.Render(types.NewError("form lookup", "MISSING_ARGS",
				"--form and --field are required",
				"Use: d365 form lookup --form <name> --field <field>"), format)
			return
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "lookup",
			Form:   lookupFormName,
			Field:  lookupFieldName,
		})
		if err != nil {
			output.Render(types.NewError("form lookup", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form lookup", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form lookup", lookupFormName, resp.Data, 0), format)
	},
}

func init() {
	formLookupCmd.Flags().StringVar(&lookupFormName, "form", "", "Form name")
	formLookupCmd.Flags().StringVar(&lookupFieldName, "field", "", "Field name")
	formCmd.AddCommand(formLookupCmd)
}