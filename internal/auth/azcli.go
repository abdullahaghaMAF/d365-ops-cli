package auth

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// AzCLIAuth implements authentication using the Azure CLI.
type AzCLIAuth struct {
	Config AuthConfig
}

func (a *AzCLIAuth) Method() string {
	return "az-cli"
}

func (a *AzCLIAuth) Authenticate(resource string) (*Token, error) {
	scope := resource
	if !strings.HasSuffix(scope, "/.default") {
		scope = strings.TrimRight(scope, "/") + "/.default"
	}

	// Check if az CLI is available
	_, err := exec.LookPath("az")
	if err != nil {
		return nil, fmt.Errorf("Azure CLI (az) not found — install from https://aka.ms/installazurecli")
	}

	// Get token using az cli
	cmd := exec.Command("az", "account", "get-access-token", "--resource", strings.TrimSuffix(scope, "/.default"), "--query", "accessToken", "-o", "tsv")
	output, err := cmd.Output()
	if err != nil {
		// Try with scope instead
		cmd = exec.Command("az", "account", "get-access-token", "--scope", scope, "--query", "{accessToken:accessToken,expiresOn:expiresOn}", "-o", "json")
		output, err = cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("az CLI token request failed: %w — make sure you are logged in with 'az login'", err)
		}

		var azResp struct {
			AccessToken string `json:"accessToken"`
			ExpiresOn   string `json:"expiresOn"`
		}
		if err := json.Unmarshal(output, &azResp); err != nil {
			return nil, fmt.Errorf("cannot parse az CLI response: %w", err)
		}

		expiresAt, _ := time.Parse("2006-01-02 15:04:05.000000", azResp.ExpiresOn)
		if expiresAt.IsZero() {
			expiresAt = time.Now().Add(1 * time.Hour)
		}

		return &Token{
			AccessToken: azResp.AccessToken,
			ExpiresAt:   expiresAt,
		}, nil
	}

	token := strings.TrimSpace(string(output))
	if token == "" {
		return nil, fmt.Errorf("az CLI returned empty token — make sure you are logged in with 'az login'")
	}

	return &Token{
		AccessToken: token,
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	}, nil
}