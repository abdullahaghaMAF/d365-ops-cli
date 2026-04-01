package cmd

import (
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/daemon"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Manage the form session daemon",
}

var daemonStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the form session daemon",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()
		server := daemon.NewServer(daemon.DefaultPort)
		if err := server.Start(); err != nil {
			output.Render(types.NewError("daemon start", "DAEMON_ERROR", err.Error(), ""), format)
		}
	},
}

var daemonStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the form session daemon",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()
		client := daemon.NewClient()

		resp, err := client.Send(daemon.DaemonRequest{Action: "shutdown"})
		if err != nil {
			output.Render(types.NewError("daemon stop", "DAEMON_ERROR", err.Error(), "Is the daemon running?"), format)
			return
		}

		output.Render(types.NewSuccess("daemon stop", "", resp.Data, 0), format)
	},
}

var daemonStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check if the daemon is running",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()
		client := daemon.NewClient()

		if client.Ping() {
			output.Render(types.NewSuccess("daemon status", "", map[string]string{
				"status": "running",
			}, 0), format)
		} else {
			output.Render(types.NewSuccess("daemon status", "", map[string]string{
				"status": "stopped",
			}, 0), format)
		}
	},
}

func init() {
	daemonCmd.AddCommand(daemonStartCmd)
	daemonCmd.AddCommand(daemonStopCmd)
	daemonCmd.AddCommand(daemonStatusCmd)
	rootCmd.AddCommand(daemonCmd)
}