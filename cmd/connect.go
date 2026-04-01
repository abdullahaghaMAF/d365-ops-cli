package cmd

import (
	
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/auth"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/config"
	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var (
	tenantID     string
	clientID     string
	clientSecret string
	authMethod   string
	profileName  string
)

var connectCmd = &cobra.Command{
	Use:   "connect [environment-url]",
	Short: "Connect to a D365 F&O environment",
	Long:  "Authenticate and establish a session with a Dynamics 365 Finance & Operations environment.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		envURL := args[0]
		format := GetOutputFormat()

		// Validate required flags
		if tenantID == "" || clientID == "" || clientSecret == "" {
			output.Render(types.NewError("connect", "MISSING_CREDENTIALS",
				"tenant-id, client-id, and client-secret are required",
				"Use: d365 connect <url> --tenant-id <tid> --client-id <cid> --client-secret <secret>"),
				format)
			return
		}

		// Set profile name default
		if profileName == "" {
			profileName = "default"
		}

		// Authenticate
		authCfg := auth.AuthConfig{
			TenantID:     tenantID,
			ClientID:     clientID,
			ClientSecret: clientSecret,
			Resource:     envURL,
		}

		authenticator, err := auth.NewAuthenticator(authMethod, authCfg)
		if err != nil {
			output.Render(types.NewError("connect", "AUTH_ERROR", err.Error(), "Supported methods: client-credentials"), format)
			return
		}

		token, err := authenticator.Authenticate(envURL)
		if err != nil {
			output.Render(types.NewError("connect", "AUTH_FAILED", err.Error(), "Check your credentials and environment URL"), format)
			return
		}

		// Save config
		cfg, err := config.Load()
		if err != nil {
			output.Render(types.NewError("connect", "CONFIG_ERROR", err.Error(), ""), format)
			return
		}

		profile := config.Profile{
			Name:         profileName,
			Environment:  envURL,
			TenantID:     tenantID,
			ClientID:     clientID,
			ClientSecret: clientSecret,
			AuthMethod:   authMethod,
			Company:      company,
		}
		cfg.AddProfile(profile)

		cfg.Session = config.Session{
			ActiveProfile: profileName,
			AccessToken:   token.AccessToken,
			ExpiresAt:     token.ExpiresAt.Format("2006-01-02T15:04:05Z"),
			Company:       company,
		}

		if err := cfg.Save(); err != nil {
			output.Render(types.NewError("connect", "SAVE_ERROR", err.Error(), ""), format)
			return
		}

		output.Render(types.NewSuccess("connect", "", map[string]string{
			"environment": envURL,
			"profile":     profileName,
			"auth_method": authMethod,
			"status":      "connected",
			"expires_at":  token.ExpiresAt.Format("2006-01-02T15:04:05Z"),
		}, 0), format)
	},
}

func init() {
	connectCmd.Flags().StringVar(&tenantID, "tenant-id", "", "Azure AD tenant ID")
	connectCmd.Flags().StringVar(&clientID, "client-id", "", "Azure AD app client ID")
	connectCmd.Flags().StringVar(&clientSecret, "client-secret", "", "Azure AD app client secret")
	connectCmd.Flags().StringVar(&authMethod, "auth-method", "client-credentials", "Authentication method")
	connectCmd.Flags().StringVar(&profileName, "profile", "default", "Profile name")
	rootCmd.AddCommand(connectCmd)
}