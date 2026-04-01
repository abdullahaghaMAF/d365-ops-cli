package cmd

import (
	"encoding/json"
	"strings"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/client"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var keysOnly bool

var dataMetadataCmd = &cobra.Command{
	Use:   "metadata [entity]",
	Short: "Fetch metadata for a D365 entity",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		entity := args[0]
		format := GetOutputFormat()

		c, err := client.NewFromConfig()
		if err != nil {
			output.Render(types.NewError("data metadata", "CLIENT_ERROR", err.Error(), ""), format)
			return
		}

		// Fetch entity metadata from $metadata endpoint
		path := "/data/" + entity + "?$top=0"
		body, status, err := c.DoRequest("GET", path, nil)
		if err != nil {
			output.Render(types.NewError("data metadata", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if status != 200 {
			output.Render(types.NewError("data metadata", "METADATA_ERROR",
				"D365 returned HTTP "+string(rune(status)),
				"Check entity name: "+entity), format)
			return
		}

		// Try to get field names from an empty response or single record
		// Fetch one record to extract field names
		path = "/data/" + entity + "?$top=1"
		body, status, err = c.DoRequest("GET", path, nil)
		if err != nil {
			output.Render(types.NewError("data metadata", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		var odataResp client.ODataResponse
		if err := json.Unmarshal(body, &odataResp); err != nil {
			output.Render(types.NewError("data metadata", "PARSE_ERROR", err.Error(), ""), format)
			return
		}

		if len(odataResp.Value) == 0 {
			output.Render(types.NewSuccess("data metadata", entity, map[string]string{
				"message": "Entity exists but has no records to extract fields from",
			}, 0), format)
			return
		}

		// Extract field names
		fields := make([]string, 0)
		for k := range odataResp.Value[0] {
			if !strings.HasPrefix(k, "@odata") {
				fields = append(fields, k)
			}
		}

		if keysOnly {
			// Filter to likely key fields (heuristic: fields ending in Id, Key, or Number)
			keyFields := make([]string, 0)
			for _, f := range fields {
				lower := strings.ToLower(f)
				if strings.HasSuffix(lower, "id") || strings.HasSuffix(lower, "key") ||
					strings.HasSuffix(lower, "number") || strings.HasSuffix(lower, "account") ||
					strings.HasSuffix(lower, "code") {
					keyFields = append(keyFields, f)
				}
			}
			output.Render(types.NewSuccess("data metadata", entity, map[string]interface{}{
				"key_fields":  keyFields,
				"total_count": len(fields),
			}, len(keyFields)), format)
			return
		}

		output.Render(types.NewSuccess("data metadata", entity, map[string]interface{}{
			"fields": fields,
			"count":  len(fields),
		}, len(fields)), format)
	},
}

func init() {
	dataMetadataCmd.Flags().BoolVar(&keysOnly, "keys", false, "Show only key/identifier fields")
	dataCmd.AddCommand(dataMetadataCmd)
}