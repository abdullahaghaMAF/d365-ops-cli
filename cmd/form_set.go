package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	setFormName  string
	setFieldName string
	setFieldValue string
)

var formSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set a field value in an open form",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		if setFormName == "" || setFieldName == "" {
			output.Render(types.NewError("form set", "MISSING_ARGS",
				"--form and --field are required",
				"Use: d365 form set --form <name> --field <field> --value <value>"), format)
			return
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "set",
			Form:   setFormName,
			Field:  setFieldName,
			Value:  setFieldValue,
		})
		if err != nil {
			output.Render(types.NewError("form set", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form set", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form set", setFormName, resp.Data, 0), format)
	},
}

func init() {
	formSetCmd.Flags().StringVar(&setFormName, "form", "", "Form name")
	formSetCmd.Flags().StringVar(&setFieldName, "field", "", "Field name")
	formSetCmd.Flags().StringVar(&setFieldValue, "value", "", "Field value")
	formCmd.AddCommand(formSetCmd)
}