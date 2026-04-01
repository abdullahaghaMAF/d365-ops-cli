package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ManagedIdentityAuth implements Azure Managed Identity authentication.
type ManagedIdentityAuth struct {
	Config AuthConfig
}

func (a *ManagedIdentityAuth) Method() string {
	return "managed-identity"
}

func (a *ManagedIdentityAuth) Authenticate(resource string) (*Token, error) {
	scope := resource
	if strings.HasSuffix(scope, "/.default") {
		scope = strings.TrimSuffix(scope, "/.default")
	}
	scope = strings.TrimRight(scope, "/")

	// Azure IMDS endpoint
	imdsURL := fmt.Sprintf(
		"http://169.254.169.254/metadata/identity/oauth2/token?api-version=2018-02-01&resource=%s",
		scope,
	)

	if a.Config.ClientID != "" {
		imdsURL += "&client_id=" + a.Config.ClientID
	}

	req, err := http.NewRequest("GET", imdsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create IMDS request: %w", err)
	}
	req.Header.Set("Metadata", "true")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("IMDS request failed — is this running on an Azure resource with managed identity? Error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read IMDS response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("IMDS returned HTTP %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   string `json:"expires_in"`
		ExpiresOn   string `json:"expires_on"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("cannot parse IMDS response: %w", err)
	}

	// Parse expires_on (unix timestamp string)
	var expiresAt time.Time
	var expiresOn int64
	if _, err := fmt.Sscanf(tokenResp.ExpiresOn, "%d", &expiresOn); err == nil {
		expiresAt = time.Unix(expiresOn, 0)
	} else {
		expiresAt = time.Now().Add(1 * time.Hour)
	}

	return &Token{
		AccessToken: tokenResp.AccessToken,
		ExpiresAt:   expiresAt,
	}, nil
}