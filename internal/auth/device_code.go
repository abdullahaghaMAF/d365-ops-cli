package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DeviceCodeAuth implements the device code OAuth2 flow.
type DeviceCodeAuth struct {
	Config AuthConfig
}

func (a *DeviceCodeAuth) Method() string {
	return "device-code"
}

func (a *DeviceCodeAuth) Authenticate(resource string) (*Token, error) {
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/devicecode", a.Config.TenantID)

	scope := resource
	if !strings.HasSuffix(scope, "/.default") {
		scope = strings.TrimRight(scope, "/") + "/.default"
	}

	form := url.Values{
		"client_id": {a.Config.ClientID},
		"scope":     {scope},
	}

	resp, err := http.PostForm(tokenURL, form)
	if err != nil {
		return nil, fmt.Errorf("device code request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read device code response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("device code request failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var deviceResp struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int    `json:"expires_in"`
		Interval        int    `json:"interval"`
		Message         string `json:"message"`
	}

	if err := json.Unmarshal(body, &deviceResp); err != nil {
		return nil, fmt.Errorf("cannot parse device code response: %w", err)
	}

	fmt.Println(deviceResp.Message)

	// Poll for token
	pollURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", a.Config.TenantID)
	pollForm := url.Values{
		"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
		"client_id":   {a.Config.ClientID},
		"device_code": {deviceResp.DeviceCode},
	}

	interval := deviceResp.Interval
	if interval == 0 {
		interval = 5
	}

	deadline := time.Now().Add(time.Duration(deviceResp.ExpiresIn) * time.Second)

	for time.Now().Before(deadline) {
		time.Sleep(time.Duration(interval) * time.Second)

		pollResp, err := http.PostForm(pollURL, pollForm)
		if err != nil {
			continue
		}

		pollBody, err := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()
		if err != nil {
			continue
		}

		if pollResp.StatusCode == http.StatusOK {
			var tokenResp struct {
				AccessToken string `json:"access_token"`
				ExpiresIn   int    `json:"expires_in"`
			}
			if err := json.Unmarshal(pollBody, &tokenResp); err != nil {
				return nil, fmt.Errorf("cannot parse token response: %w", err)
			}
			return &Token{
				AccessToken: tokenResp.AccessToken,
				ExpiresAt:   time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
			}, nil
		}

		// Check for pending or error
		var errResp struct {
			Error string `json:"error"`
		}
		json.Unmarshal(pollBody, &errResp)

		switch errResp.Error {
		case "authorization_pending":
			continue
		case "slow_down":
			interval += 5
			continue
		case "expired_token":
			return nil, fmt.Errorf("device code expired — please try again")
		default:
			if errResp.Error != "" {
				return nil, fmt.Errorf("authentication error: %s", errResp.Error)
			}
		}
	}

	return nil, fmt.Errorf("device code flow timed out")
}