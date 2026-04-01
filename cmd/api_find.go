package cmd

import (
	"encoding/json"
	"strings"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/client"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var apiFindCmd = &cobra.Command{
	Use:   "find [search]",
	Short: "Search for available D365 actions and functions",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		search := strings.ToLower(args[0])
		format := GetOutputFormat()

		c, err := client.NewFromConfig()
		if err != nil {
			output.Render(types.NewError("api find", "CLIENT_ERROR", err.Error(), ""), format)
			return
		}

		// Query the OData metadata for actions
		body, status, err := c.DoRequest("GET", "/data/$metadata", nil)
		if err != nil {
			output.Render(types.NewError("api find", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if status != 200 {
			output.Render(types.NewError("api find", "HTTP_ERROR",
				"D365 returned HTTP "+string(rune(status)),
				"Check your connection"), format)
			return
		}

		// Parse XML metadata to find actions (simplified: search raw text)
		content := string(body)
		lines := strings.Split(content, "\n")
		matches := make([]map[string]string, 0)

		for _, line := range lines {
			if strings.Contains(strings.ToLower(line), search) {
				if strings.Contains(line, "Action Name=") || strings.Contains(line, "Function Name=") {
					// Extract name from XML attribute
					name := extractXMLAttr(line, "Name")
					if name != "" {
						actionType := "Action"
						if strings.Contains(line, "Function") {
							actionType = "Function"
						}
						matches = append(matches, map[string]string{
							"name": name,
							"type": actionType,
						})
					}
				}
			}
		}

		if len(matches) == 0 {
			// Fallback: return raw search matches
			rawMatches := make([]map[string]string, 0)
			for _, line := range lines {
				trimmed := strings.TrimSpace(line)
				if strings.Contains(strings.ToLower(trimmed), search) && len(trimmed) < 200 {
					rawMatches = append(rawMatches, map[string]string{
						"match": trimmed,
					})
				}
			}

			if len(rawMatches) == 0 {
				output.Render(types.NewError("api find", "NOT_FOUND",
					"No actions matching '"+search+"'",
					"Try a broader search term"), format)
				return
			}

			// Limit raw matches
			if len(rawMatches) > 20 {
				rawMatches = rawMatches[:20]
			}

			output.Render(types.NewSuccess("api find", "", rawMatches, len(rawMatches)), format)
			return
		}

		output.Render(types.NewSuccess("api find", "", matches, len(matches)), format)
	},
}

func extractXMLAttr(line string, attr string) string {
	search := attr + `="`
	idx := strings.Index(line, search)
	if idx == -1 {
		return ""
	}
	start := idx + len(search)
	end := strings.Index(line[start:], `"`)
	if end == -1 {
		return ""
	}
	return line[start : start+end]
}

func init() {
	// Avoid conflict: this shadows the json import if unused
	_ = json.Unmarshal
	apiCmd.AddCommand(apiFindCmd)
}