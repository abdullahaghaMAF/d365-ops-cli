package cmd

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/spf13/cobra"
)

var docsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Open documentation in the browser",
	Run: func(cmd *cobra.Command, args []string) {
		url := "https://github.com/abdullahaghaMAF/d365-ops-cli"
		fmt.Printf("Opening documentation: %s\n", url)

		switch runtime.GOOS {
		case "windows":
			exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		case "darwin":
			exec.Command("open", url).Start()
		default:
			exec.Command("xdg-open", url).Start()
		}
	},
}

func init() {
	rootCmd.AddCommand(docsCmd)
}