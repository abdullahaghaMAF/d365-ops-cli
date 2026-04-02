package client

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/config"
)

// Client handles HTTP communication with D365 F&O.
type Client struct {
	BaseURL    string
	Token      string
	Company    string
	HTTPClient *http.Client
}

// RetryConfig holds retry settings.
type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
}

// DefaultRetryConfig returns default retry settings.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		BaseDelay:  1 * time.Second,
	}
}

// NewFromConfig creates a Client from the saved config.
func NewFromConfig() (*Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("cannot load config: %w", err)
	}

	profile := cfg.GetActiveProfile()
	if profile == nil {
		return nil, fmt.Errorf("not connected — use 'd365 connect' first")
	}

	if cfg.Session.AccessToken == "" {
		return nil, fmt.Errorf("no access token — use 'd365 connect' to authenticate")
	}

	// Check expiry
	if cfg.Session.ExpiresAt != "" {
		expiresAt, err := time.Parse("2006-01-02T15:04:05Z", cfg.Session.ExpiresAt)
		if err == nil && time.Now().After(expiresAt) {
			return nil, fmt.Errorf("token expired — use 'd365 connect' to re-authenticate")
		}
	}

	company := cfg.Session.Company
	if company == "" {
		company = profile.Company
	}

	return &Client{
		BaseURL: strings.TrimRight(profile.Environment, "/"),
		Token:   cfg.Session.AccessToken,
		Company: company,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// DoRequest executes an HTTP request against D365 with retry logic.
func (c *Client) DoRequest(method, path string, body io.Reader) ([]byte, int, error) {
	retryCfg := DefaultRetryConfig()
	var lastErr error

	for attempt := 0; attempt <= retryCfg.MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(retryCfg.BaseDelay * time.Duration(attempt))
		}

		respBody, status, err := c.doRequestOnce(method, path, body)
		if err == nil && status < 500 {
			return respBody, status, nil
		}

		lastErr = err
		if err == nil {
			lastErr = fmt.Errorf("server error HTTP %d", status)
		}

		// Don't retry non-GET requests to avoid duplicate writes
		if method != "GET" {
			return respBody, status, lastErr
		}
	}

	return nil, 0, fmt.Errorf("request failed after %d retries: %w", retryCfg.MaxRetries, lastErr)
}

func (c *Client) doRequestOnce(method, path string, body io.Reader) ([]byte, int, error) {
	url := c.BaseURL + path

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, 0, fmt.Errorf("cannot create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if c.Company != "" {
		if !strings.Contains(path, "cross-company") {
			if strings.Contains(path, "?") {
				req.URL.RawQuery += "&cross-company=true"
			} else {
				req.URL.RawQuery = "cross-company=true"
			}
		}
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("cannot read response: %w", err)
	}

	return respBody, resp.StatusCode, nil
}