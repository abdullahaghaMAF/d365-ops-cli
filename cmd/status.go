package cmd

import (
	"time"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/config"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current connection status",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		cfg, err := config.Load()
		if err != nil {
			output.Render(types.NewError("status", "CONFIG_ERROR", err.Error(), ""), format)
			return
		}

		profile := cfg.GetActiveProfile()
		if profile == nil {
			output.Render(types.NewError("status", "NOT_CONNECTED",
				"No active connection",
				"Use: d365 connect <environment-url> to connect"), format)
			return
		}

		// Check token expiry
		status := "connected"
		if cfg.Session.ExpiresAt != "" {
			expiresAt, err := time.Parse("2006-01-02T15:04:05Z", cfg.Session.ExpiresAt)
			if err == nil && time.Now().After(expiresAt) {
				status = "expired"
			}
		}

		data := map[string]string{
			"profile":     profile.Name,
			"environment": profile.Environment,
			"auth_method": profile.AuthMethod,
			"company":     cfg.Session.Company,
			"status":      status,
			"expires_at":  cfg.Session.ExpiresAt,
		}

		output.Render(types.NewSuccess("status", "", data, 0), format)
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}