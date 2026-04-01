package cmd

import (
	"encoding/json"
	"strings"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/client"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var dataFindTypeCmd = &cobra.Command{
	Use:   "find-type [search]",
	Short: "Search for available D365 entity names",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		search := strings.ToLower(args[0])
		format := GetOutputFormat()

		c, err := client.NewFromConfig()
		if err != nil {
			output.Render(types.NewError("data find-type", "CLIENT_ERROR", err.Error(), ""), format)
			return
		}

		// Get the root OData endpoint which lists all entities
		body, status, err := c.DoRequest("GET", "/data/", nil)
		if err != nil {
			output.Render(types.NewError("data find-type", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if status != 200 {
			output.Render(types.NewError("data find-type", "HTTP_ERROR",
				string(body), "Check your connection"), format)
			return
		}

		var result struct {
			Value []struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"value"`
		}

		if err := json.Unmarshal(body, &result); err != nil {
			output.Render(types.NewError("data find-type", "PARSE_ERROR", err.Error(), ""), format)
			return
		}

		// Filter by search term
		matches := make([]map[string]string, 0)
		for _, item := range result.Value {
			if strings.Contains(strings.ToLower(item.Name), search) {
				matches = append(matches, map[string]string{
					"name": item.Name,
					"url":  item.URL,
				})
			}
		}

		if len(matches) == 0 {
			output.Render(types.NewError("data find-type", "NOT_FOUND",
				"No entities matching '"+search+"'",
				"Try a broader search term"), format)
			return
		}

		output.Render(types.NewSuccess("data find-type", "", matches, len(matches)), format)
	},
}

func init() {
	dataCmd.AddCommand(dataFindTypeCmd)
}