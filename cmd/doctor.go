package cmd

import (
	"net"
	"os"
	"time"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/config"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check CLI configuration, auth, and connectivity",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()
		checks := make([]map[string]string, 0)

		// Check 1: Config directory
		configDir, err := config.ConfigDir()
		if err != nil {
			checks = append(checks, map[string]string{"check": "config_dir", "status": "FAIL", "detail": err.Error()})
		} else {
			checks = append(checks, map[string]string{"check": "config_dir", "status": "OK", "detail": configDir})
		}

		// Check 2: Config file
		cfg, err := config.Load()
		if err != nil {
			checks = append(checks, map[string]string{"check": "config_file", "status": "FAIL", "detail": err.Error()})
		} else {
			checks = append(checks, map[string]string{"check": "config_file", "status": "OK", "detail": "loaded"})
		}

		// Check 3: Active profile
		if cfg != nil {
			profile := cfg.GetActiveProfile()
			if profile == nil {
				checks = append(checks, map[string]string{"check": "active_profile", "status": "WARN", "detail": "no active profile"})
			} else {
				checks = append(checks, map[string]string{"check": "active_profile", "status": "OK", "detail": profile.Name})

				// Check 4: DNS resolution
				envHost := profile.Environment
				if len(envHost) > 8 {
					// Strip protocol
					host := envHost
					for _, prefix := range []string{"https://", "http://"} {
						if len(host) > len(prefix) && host[:len(prefix)] == prefix {
							host = host[len(prefix):]
						}
					}
					// Strip trailing slash and path
					if idx := indexOf(host, "/"); idx != -1 {
						host = host[:idx]
					}

					_, err := net.LookupHost(host)
					if err != nil {
						checks = append(checks, map[string]string{"check": "dns", "status": "FAIL", "detail": "cannot resolve " + host})
					} else {
						checks = append(checks, map[string]string{"check": "dns", "status": "OK", "detail": host})
					}
				}

				// Check 5: Token status
				if cfg.Session.AccessToken == "" {
					checks = append(checks, map[string]string{"check": "auth_token", "status": "FAIL", "detail": "no token"})
				} else {
					if cfg.Session.ExpiresAt != "" {
						expiresAt, err := time.Parse("2006-01-02T15:04:05Z", cfg.Session.ExpiresAt)
						if err == nil && time.Now().After(expiresAt) {
							checks = append(checks, map[string]string{"check": "auth_token", "status": "EXPIRED", "detail": cfg.Session.ExpiresAt})
						} else {
							checks = append(checks, map[string]string{"check": "auth_token", "status": "OK", "detail": "expires " + cfg.Session.ExpiresAt})
						}
					} else {
						checks = append(checks, map[string]string{"check": "auth_token", "status": "OK", "detail": "present"})
					}
				}
			}
		}

		// Check 6: Go environment
		gopath := os.Getenv("GOPATH")
		if gopath == "" {
			gopath = "(default)"
		}
		checks = append(checks, map[string]string{"check": "go_env", "status": "OK", "detail": "GOPATH=" + gopath})

		output.Render(types.NewSuccess("doctor", "", checks, len(checks)), format)
	},
}

func indexOf(s string, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}