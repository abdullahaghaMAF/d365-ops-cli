package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/batch"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var batchFile string

var batchCmd = &cobra.Command{
	Use:   "batch",
	Short: "Execute multiple commands from a JSONL file or stdin",
	Long: `Execute batch commands from a JSONL file. Each line is a JSON object:
{"action":"find","entity":"CustomersV3","query":"$top=5&$select=CustomerAccount,Name"}
{"action":"create","entity":"CustomersV3","body":{"CustomerAccount":"CUST001","Name":"Test"}}
{"action":"update","entity":"CustomersV3","key":"'CUST001'","body":{"Name":"Updated"}}
{"action":"delete","entity":"CustomersV3","key":"'CUST001'"}`,
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		var results []batch.Result
		var err error

		if batchFile != "" {
			results, err = batch.ExecuteFile(batchFile)
		} else {
			results, err = batch.ExecuteStdin()
		}

		if err != nil {
			output.Render(types.NewError("batch", "BATCH_ERROR", err.Error(), ""), format)
			return
		}

		// Summary
		succeeded := 0
		failed := 0
		for _, r := range results {
			if r.Response.Success {
				succeeded++
			} else {
				failed++
			}
		}

		output.Render(types.NewSuccess("batch", "", map[string]interface{}{
			"total":     len(results),
			"succeeded": succeeded,
			"failed":    failed,
			"results":   results,
		}, len(results)), format)
	},
}

func init() {
	batchCmd.Flags().StringVarP(&batchFile, "file", "f", "", "Path to JSONL batch file (reads stdin if not set)")
	rootCmd.AddCommand(batchCmd)
}