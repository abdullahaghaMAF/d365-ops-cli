package cmd

import (
	"fmt"
	"os"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	outputFormat string
	company      string
	verbose      bool
)

var rootCmd = &cobra.Command{
	Use:   "d365",
	Short: "CLI for Dynamics 365 Finance & Operations",
	Long:  "A structured, scriptable CLI for Dynamics 365 Finance & Operations.\nDesigned for AI agents with full human usability.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "", "Output format: json, table, csv, raw (default: auto-detect)")
	rootCmd.PersistentFlags().StringVarP(&company, "company", "c", "", "D365 company/legal entity to use")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
}

// GetOutputFormat returns the resolved output format.
func GetOutputFormat() output.Format {
	if outputFormat != "" {
		return output.Format(outputFormat)
	}
	return output.DefaultFormat()
}

// GetCompany returns the company flag value.
func GetCompany() string {
	return company
}

// IsVerbose returns whether verbose mode is on.
func IsVerbose() bool {
	return verbose
}