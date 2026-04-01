package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/auth"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/config"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var quickstartCmd = &cobra.Command{
	Use:   "quickstart",
	Short: "Interactive guided setup for connecting to D365",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()
		reader := bufio.NewReader(os.Stdin)

		fmt.Println("=== D365 CLI Quickstart ===")
		fmt.Println()

		// Environment URL
		fmt.Print("D365 Environment URL (e.g. https://your-env.operations.dynamics.com): ")
		envURL, _ := reader.ReadString('\n')
		envURL = strings.TrimSpace(envURL)
		if envURL == "" {
			output.Render(types.NewError("quickstart", "MISSING_INPUT", "Environment URL is required", ""), format)
			return
		}

		// Auth method
		fmt.Println()
		fmt.Println("Authentication methods:")
		fmt.Println("  1. client-credentials  (app registration with secret)")
		fmt.Println("  2. device-code          (sign in via browser with code)")
		fmt.Println("  3. browser              (opens browser for sign-in)")
		fmt.Println("  4. az-cli               (use existing Azure CLI session)")
		fmt.Println("  5. managed-identity     (Azure VM/App Service)")
		fmt.Print("Choose auth method [1-5] (default: 1): ")
		authChoice, _ := reader.ReadString('\n')
		authChoice = strings.TrimSpace(authChoice)

		authMethodMap := map[string]string{
			"":  "client-credentials",
			"1": "client-credentials",
			"2": "device-code",
			"3": "browser",
			"4": "az-cli",
			"5": "managed-identity",
		}

		selectedAuth, ok := authMethodMap[authChoice]
		if !ok {
			output.Render(types.NewError("quickstart", "INVALID_CHOICE", "Invalid auth method choice", "Choose 1-5"), format)
			return
		}

		// Collect credentials based on method
		var tid, cid, csecret string

		switch selectedAuth {
		case "client-credentials":
			fmt.Print("Tenant ID: ")
			tid, _ = reader.ReadString('\n')
			tid = strings.TrimSpace(tid)

			fmt.Print("Client ID: ")
			cid, _ = reader.ReadString('\n')
			cid = strings.TrimSpace(cid)

			fmt.Print("Client Secret: ")
			csecret, _ = reader.ReadString('\n')
			csecret = strings.TrimSpace(csecret)

			if tid == "" || cid == "" || csecret == "" {
				output.Render(types.NewError("quickstart", "MISSING_CREDENTIALS",
					"Tenant ID, Client ID, and Client Secret are all required",
					""), format)
				return
			}

		case "device-code", "browser":
			fmt.Print("Tenant ID: ")
			tid, _ = reader.ReadString('\n')
			tid = strings.TrimSpace(tid)

			fmt.Print("Client ID: ")
			cid, _ = reader.ReadString('\n')
			cid = strings.TrimSpace(cid)

			if tid == "" || cid == "" {
				output.Render(types.NewError("quickstart", "MISSING_CREDENTIALS",
					"Tenant ID and Client ID are required",
					""), format)
				return
			}

		case "az-cli":
			fmt.Println("Using existing Azure CLI session...")

		case "managed-identity":
			fmt.Print("Client ID (optional, for user-assigned identity): ")
			cid, _ = reader.ReadString('\n')
			cid = strings.TrimSpace(cid)
		}

		// Company
		fmt.Print("Default company/legal entity (optional): ")
		comp, _ := reader.ReadString('\n')
		comp = strings.TrimSpace(comp)

		// Profile name
		fmt.Print("Profile name (default: default): ")
		profName, _ := reader.ReadString('\n')
		profName = strings.TrimSpace(profName)
		if profName == "" {
			profName = "default"
		}

		fmt.Println()
		fmt.Println("Connecting...")

		// Authenticate
		authCfg := auth.AuthConfig{
			TenantID:     tid,
			ClientID:     cid,
			ClientSecret: csecret,
			Resource:     envURL,
		}

		authenticator, err := auth.NewAuthenticator(selectedAuth, authCfg)
		if err != nil {
			output.Render(types.NewError("quickstart", "AUTH_ERROR", err.Error(), ""), format)
			return
		}

		token, err := authenticator.Authenticate(envURL)
		if err != nil {
			output.Render(types.NewError("quickstart", "AUTH_FAILED", err.Error(), "Check your credentials"), format)
			return
		}

		// Save config
		cfg, err := config.Load()
		if err != nil {
			output.Render(types.NewError("quickstart", "CONFIG_ERROR", err.Error(), ""), format)
			return
		}

		profile := config.Profile{
			Name:         profName,
			Environment:  envURL,
			TenantID:     tid,
			ClientID:     cid,
			ClientSecret: csecret,
			AuthMethod:   selectedAuth,
			Company:      comp,
		}
		cfg.AddProfile(profile)

		cfg.Session = config.Session{
			ActiveProfile: profName,
			AccessToken:   token.AccessToken,
			ExpiresAt:     token.ExpiresAt.Format("2006-01-02T15:04:05Z"),
			Company:       comp,
		}

		if err := cfg.Save(); err != nil {
			output.Render(types.NewError("quickstart", "SAVE_ERROR", err.Error(), ""), format)
			return
		}

		fmt.Println()
		fmt.Println("=== Setup Complete! ===")
		fmt.Println()
		fmt.Println("Try these commands:")
		fmt.Println("  d365 status                    # Check connection")
		fmt.Println("  d365 data find-type customer   # Find entity names")
		fmt.Println("  d365 data find CustomersV3 --query '$top=5&$select=CustomerAccount,Name'")
		fmt.Println("  d365 doctor                    # Run diagnostics")
		fmt.Println()

		output.Render(types.NewSuccess("quickstart", "", map[string]string{
			"status":      "connected",
			"profile":     profName,
			"environment": envURL,
			"auth_method": selectedAuth,
		}, 0), format)
	},
}

func init() {
	rootCmd.AddCommand(quickstartCmd)
}