package cmd

import (
	"fmt"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var promptCmd = &cobra.Command{
	Use:    "prompt",
	Hidden: true,
	Short:  "Alias for agent-prompt",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		prompt := generateAgentPrompt()

		if format == output.FormatRaw || format == output.FormatTable {
			fmt.Println(prompt)
			return
		}

		output.Render(types.NewSuccess("prompt", "", map[string]string{
			"prompt": prompt,
		}, 1), format)
	},
}

func init() {
	rootCmd.AddCommand(promptCmd)
}