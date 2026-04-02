package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// AzureCredential provides a unified interface for obtaining tokens
// using Azure's default credential chain.
type AzureCredential struct {
	TenantID string
	ClientID string
}

// TokenResponse represents a parsed token from any Azure auth flow.
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ExpiresOn   string `json:"expires_on"`
	TokenType   string `json:"token_type"`
}

// GetTokenFromIMDS attempts to get a token from the Azure Instance Metadata Service.
func GetTokenFromIMDS(resource string, clientID string) (*Token, error) {
	scope := strings.TrimRight(resource, "/")

	imdsURL := fmt.Sprintf(
		"http://169.254.169.254/metadata/identity/oauth2/token?api-version=2018-02-01&resource=%s",
		scope,
	)

	if clientID != "" {
		imdsURL += "&client_id=" + clientID
	}

	req, err := http.NewRequest("GET", imdsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create IMDS request: %w", err)
	}
	req.Header.Set("Metadata", "true")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("IMDS not available: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read IMDS response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("IMDS returned HTTP %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("cannot parse IMDS response: %w", err)
	}

	var expiresAt time.Time
	var expiresOn int64
	if _, err := fmt.Sscanf(tokenResp.ExpiresOn, "%d", &expiresOn); err == nil {
		expiresAt = time.Unix(expiresOn, 0)
	} else {
		expiresAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	}

	return &Token{
		AccessToken: tokenResp.AccessToken,
		ExpiresAt:   expiresAt,
	}, nil
}

// IsRunningOnAzure checks if the code is running on an Azure resource
// by attempting to reach the IMDS endpoint.
func IsRunningOnAzure() bool {
	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequest("GET", "http://169.254.169.254/metadata/instance?api-version=2021-02-01", nil)
	if err != nil {
		return false
	}
	req.Header.Set("Metadata", "true")

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}