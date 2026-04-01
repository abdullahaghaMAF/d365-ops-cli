package cmd

import (
	"fmt"
	"os"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/client"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/guardrails"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var dataQuery string

var dataFindCmd = &cobra.Command{
	Use:   "find [entity]",
	Short: "Query records from a D365 entity",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		entity := args[0]
		format := GetOutputFormat()

		// Guardrail: entity name suggestions
		entityWarnings := guardrails.ValidateEntity(entity)
		for _, w := range entityWarnings {
			fmt.Fprintf(os.Stderr, "WARNING [%s]: %s\n", w.Code, w.Message)
		}

		// Guardrail: query warnings
		queryWarnings := guardrails.CheckQuery(entity, dataQuery)
		for _, w := range queryWarnings {
			fmt.Fprintf(os.Stderr, "WARNING [%s]: %s\n", w.Code, w.Message)
		}

		c, err := client.NewFromConfig()
		if err != nil {
			output.Render(types.NewError("data find", "CLIENT_ERROR", err.Error(), ""), format)
			return
		}

		if company := GetCompany(); company != "" {
			c.Company = company
		}

		result, err := c.GetEntity(entity, dataQuery)
		if err != nil {
			output.Render(types.NewError("data find", "QUERY_ERROR", err.Error(), "Check entity name and query syntax"), format)
			return
		}

		output.Render(types.NewSuccess("data find", entity, result.Value, len(result.Value)), format)
	},
}

func init() {
	dataFindCmd.Flags().StringVar(&dataQuery, "query", "", "OData query string (e.g. '$top=5&$select=Field1,Field2')")
	dataCmd.AddCommand(dataFindCmd)
}