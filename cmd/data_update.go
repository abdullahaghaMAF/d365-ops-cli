package cmd

import (
	"encoding/json"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/client"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	updateKey  string
	updateBody string
)

var dataUpdateCmd = &cobra.Command{
	Use:   "update [entity]",
	Short: "Update an existing record in a D365 entity",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		entity := args[0]
		format := GetOutputFormat()

		if updateKey == "" || updateBody == "" {
			output.Render(types.NewError("data update", "MISSING_ARGS",
				"--key and --body are required",
				"Use: d365 data update <entity> --key \"'keyValue'\" --body '{\"Field\":\"Value\"}'"), format)
			return
		}

		var data map[string]interface{}
		if err := json.Unmarshal([]byte(updateBody), &data); err != nil {
			output.Render(types.NewError("data update", "INVALID_JSON", err.Error(), "Ensure --body is valid JSON"), format)
			return
		}

		c, err := client.NewFromConfig()
		if err != nil {
			output.Render(types.NewError("data update", "CLIENT_ERROR", err.Error(), ""), format)
			return
		}

		if company := GetCompany(); company != "" {
			c.Company = company
		}

		if err := c.UpdateEntity(entity, updateKey, data); err != nil {
			output.Render(types.NewError("data update", "UPDATE_ERROR", err.Error(), "Check entity name, key, and field values"), format)
			return
		}

		output.Render(types.NewSuccess("data update", entity, map[string]string{
			"status": "updated",
			"key":    updateKey,
		}, 1), format)
	},
}

func init() {
	dataUpdateCmd.Flags().StringVar(&updateKey, "key", "", "Record key (e.g. \"'CUST001'\")")
	dataUpdateCmd.Flags().StringVar(&updateBody, "body", "", "JSON body with fields to update")
	dataCmd.AddCommand(dataUpdateCmd)
}