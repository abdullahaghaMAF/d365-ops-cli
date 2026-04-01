package cmd

import (
	"encoding/json"
	"strconv"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	gridFormName string
	gridRow      string
	gridBody     string
)

var formGridSelectCmd = &cobra.Command{
	Use:   "grid-select",
	Short: "Select a row in the form grid",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		if gridFormName == "" || gridRow == "" {
			output.Render(types.NewError("form grid-select", "MISSING_ARGS",
				"--form and --row are required",
				"Use: d365 form grid-select --form <name> --row <index>"), format)
			return
		}

		rowNum, err := strconv.Atoi(gridRow)
		if err != nil {
			output.Render(types.NewError("form grid-select", "INVALID_ROW", "Row must be a number", ""), format)
			return
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "grid-select",
			Form:   gridFormName,
			Row:    rowNum,
		})
		if err != nil {
			output.Render(types.NewError("form grid-select", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form grid-select", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form grid-select", gridFormName, resp.Data, 0), format)
	},
}

var formGridAddCmd = &cobra.Command{
	Use:   "grid-add",
	Short: "Add a row to the form grid",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		if gridFormName == "" || gridBody == "" {
			output.Render(types.NewError("form grid-add", "MISSING_ARGS",
				"--form and --body are required",
				"Use: d365 form grid-add --form <name> --body '{...}'"), format)
			return
		}

		var data map[string]interface{}
		if err := json.Unmarshal([]byte(gridBody), &data); err != nil {
			output.Render(types.NewError("form grid-add", "INVALID_JSON", err.Error(), ""), format)
			return
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "grid-add",
			Form:   gridFormName,
			Data:   data,
		})
		if err != nil {
			output.Render(types.NewError("form grid-add", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form grid-add", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form grid-add", gridFormName, resp.Data, 0), format)
	},
}

var formGridRemoveCmd = &cobra.Command{
	Use:   "grid-remove",
	Short: "Remove a row from the form grid",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		if gridFormName == "" || gridRow == "" {
			output.Render(types.NewError("form grid-remove", "MISSING_ARGS",
				"--form and --row are required",
				"Use: d365 form grid-remove --form <name> --row <index>"), format)
			return
		}

		rowNum, err := strconv.Atoi(gridRow)
		if err != nil {
			output.Render(types.NewError("form grid-remove", "INVALID_ROW", "Row must be a number", ""), format)
			return
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "grid-remove",
			Form:   gridFormName,
			Row:    rowNum,
		})
		if err != nil {
			output.Render(types.NewError("form grid-remove", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form grid-remove", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form grid-remove", gridFormName, resp.Data, 0), format)
	},
}

var formGridDataCmd = &cobra.Command{
	Use:   "grid-data",
	Short: "Get all rows from the form grid",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		if gridFormName == "" {
			output.Render(types.NewError("form grid-data", "MISSING_ARGS",
				"--form is required",
				"Use: d365 form grid-data --form <name>"), format)
			return
		}

		client := daemon.NewClient()
		resp, err := client.Send(daemon.DaemonRequest{
			Action: "grid-data",
			Form:   gridFormName,
		})
		if err != nil {
			output.Render(types.NewError("form grid-data", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if !resp.Success {
			output.Render(types.NewError("form grid-data", "FORM_ERROR", resp.Error, ""), format)
			return
		}

		output.Render(types.NewSuccess("form grid-data", gridFormName, resp.Data, 0), format)
	},
}

func init() {
	formGridSelectCmd.Flags().StringVar(&gridFormName, "form", "", "Form name")
	formGridSelectCmd.Flags().StringVar(&gridRow, "row", "", "Row index")

	formGridAddCmd.Flags().StringVar(&gridFormName, "form", "", "Form name")
	formGridAddCmd.Flags().StringVar(&gridBody, "body", "", "JSON row data")

	formGridRemoveCmd.Flags().StringVar(&gridFormName, "form", "", "Form name")
	formGridRemoveCmd.Flags().StringVar(&gridRow, "row", "", "Row index")

	formGridDataCmd.Flags().StringVar(&gridFormName, "form", "", "Form name")

	formCmd.AddCommand(formGridSelectCmd)
	formCmd.AddCommand(formGridAddCmd)
	formCmd.AddCommand(formGridRemoveCmd)
	formCmd.AddCommand(formGridDataCmd)
}