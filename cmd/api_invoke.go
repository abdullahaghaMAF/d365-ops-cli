package cmd

import (
	"encoding/json"
	"strings"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/client"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	invokeEntity string
	invokeBody   string
)

var apiInvokeCmd = &cobra.Command{
	Use:   "invoke [action-name]",
	Short: "Invoke a D365 action or function",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		action := args[0]
		format := GetOutputFormat()

		c, err := client.NewFromConfig()
		if err != nil {
			output.Render(types.NewError("api invoke", "CLIENT_ERROR", err.Error(), ""), format)
			return
		}

		if company := GetCompany(); company != "" {
			c.Company = company
		}

		// Build the action path
		var path string
		if invokeEntity != "" {
			path = "/data/" + invokeEntity + "/Microsoft.Dynamics.DataEntities." + action
		} else {
			path = "/data/Microsoft.Dynamics.DataEntities." + action
		}

		var bodyReader *strings.Reader
		if invokeBody != "" {
			bodyReader = strings.NewReader(invokeBody)
		} else {
			bodyReader = strings.NewReader("{}")
		}

		body, status, err := c.DoRequest("POST", path, bodyReader)
		if err != nil {
			output.Render(types.NewError("api invoke", "REQUEST_ERROR", err.Error(), ""), format)
			return
		}

		if status < 200 || status >= 300 {
			output.Render(types.NewError("api invoke", "ACTION_ERROR",
				"D365 returned HTTP "+strings.TrimSpace(string(rune(status)))+": "+string(body),
				"Check action name, entity, and parameters"), format)
			return
		}

		var result interface{}
		if len(body) > 0 {
			if err := json.Unmarshal(body, &result); err != nil {
				// Not JSON, return as raw string
				result = map[string]string{"raw_response": string(body)}
			}
		} else {
			result = map[string]string{"status": "success"}
		}

		output.Render(types.NewSuccess("api invoke", action, result, 1), format)
	},
}

func init() {
	apiInvokeCmd.Flags().StringVar(&invokeEntity, "entity", "", "Entity to invoke action on (optional for unbound actions)")
	apiInvokeCmd.Flags().StringVar(&invokeBody, "body", "", "JSON body for the action parameters")
	apiCmd.AddCommand(apiInvokeCmd)
}
