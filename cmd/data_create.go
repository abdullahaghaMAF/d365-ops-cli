package cmd

import (
	"encoding/json"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/client"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var createBody string

var dataCreateCmd = &cobra.Command{
	Use:   "create [entity]",
	Short: "Create a new record in a D365 entity",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		entity := args[0]
		format := GetOutputFormat()

		if createBody == "" {
			output.Render(types.NewError("data create", "MISSING_BODY",
				"--body is required",
				"Use: d365 data create <entity> --body '{\"Field\":\"Value\"}'"), format)
			return
		}

		var data map[string]interface{}
		if err := json.Unmarshal([]byte(createBody), &data); err != nil {
			output.Render(types.NewError("data create", "INVALID_JSON", err.Error(), "Ensure --body is valid JSON"), format)
			return
		}

		c, err := client.NewFromConfig()
		if err != nil {
			output.Render(types.NewError("data create", "CLIENT_ERROR", err.Error(), ""), format)
			return
		}

		if company := GetCompany(); company != "" {
			c.Company = company
		}

		result, err := c.CreateEntity(entity, data)
		if err != nil {
			output.Render(types.NewError("data create", "CREATE_ERROR", err.Error(), "Check entity name and field values"), format)
			return
		}

		output.Render(types.NewSuccess("data create", entity, result, 1), format)
	},
}

func init() {
	dataCreateCmd.Flags().StringVar(&createBody, "body", "", "JSON body for the new record")
	dataCmd.AddCommand(dataCreateCmd)
}