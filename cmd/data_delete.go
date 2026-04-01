package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/client"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/guardrails"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	deleteKey   string
	forceDelete bool
)

var dataDeleteCmd = &cobra.Command{
	Use:   "delete [entity]",
	Short: "Delete a record from a D365 entity",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		entity := args[0]
		format := GetOutputFormat()

		if deleteKey == "" {
			output.Render(types.NewError("data delete", "MISSING_KEY",
				"--key is required",
				"Use: d365 data delete <entity> --key \"'keyValue'\""), format)
			return
		}

		// Guardrail: validate delete
		if err := guardrails.ValidateDelete(entity, deleteKey); err != nil {
			output.Render(types.NewError("data delete", "GUARDRAIL_BLOCK", err.Error(), ""), format)
			return
		}

		// Confirmation guardrail
		if !forceDelete {
			fmt.Printf("Are you sure you want to delete %s(%s)? [y/N]: ", entity, deleteKey)
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				output.Render(types.NewSuccess("data delete", entity, map[string]string{
					"status": "cancelled",
				}, 0), format)
				return
			}
		}

		c, err := client.NewFromConfig()
		if err != nil {
			output.Render(types.NewError("data delete", "CLIENT_ERROR", err.Error(), ""), format)
			return
		}

		if company := GetCompany(); company != "" {
			c.Company = company
		}

		if err := c.DeleteEntity(entity, deleteKey); err != nil {
			output.Render(types.NewError("data delete", "DELETE_ERROR", err.Error(), "Check entity name and key"), format)
			return
		}

		output.Render(types.NewSuccess("data delete", entity, map[string]string{
			"status": "deleted",
			"key":    deleteKey,
		}, 1), format)
	},
}

func init() {
	dataDeleteCmd.Flags().StringVar(&deleteKey, "key", "", "Record key to delete")
	dataDeleteCmd.Flags().BoolVar(&forceDelete, "force", false, "Skip confirmation prompt")
	dataCmd.AddCommand(dataDeleteCmd)
}