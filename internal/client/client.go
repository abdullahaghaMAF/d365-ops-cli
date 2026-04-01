package client

import (
	"encoding/json"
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

// DoRequest executes an HTTP request against D365.
func (c *Client) DoRequest(method, path string, body io.Reader) ([]byte, int, error) {
	url := c.BaseURL + path

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, 0, fmt.Errorf("cannot create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if c.Company != "" {
		// Add cross-company parameter if not already in path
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

// ODataResponse represents a standard D365 OData response.
type ODataResponse struct {
	Value    []map[string]interface{} `json:"value"`
	NextLink string                   `json:"@odata.nextLink,omitempty"`
	Count    int                      `json:"@odata.count,omitempty"`
}

// GetEntity queries a D365 entity with an OData query string.
func (c *Client) GetEntity(entity string, query string) (*ODataResponse, error) {
	path := "/data/" + entity
	if query != "" {
		path += "?" + query
	}

	body, status, err := c.DoRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	if status != http.StatusOK {
		return nil, fmt.Errorf("D365 returned HTTP %d: %s", status, string(body))
	}

	var odataResp ODataResponse
	if err := json.Unmarshal(body, &odataResp); err != nil {
		return nil, fmt.Errorf("cannot parse OData response: %w", err)
	}

	return &odataResp, nil
}

// CreateEntity creates a new record in a D365 entity.
func (c *Client) CreateEntity(entity string, data map[string]interface{}) (map[string]interface{}, error) {
	path := "/data/" + entity

	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("cannot serialize data: %w", err)
	}

	body, status, err := c.DoRequest("POST", path, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, err
	}

	if status != http.StatusCreated && status != http.StatusOK {
		return nil, fmt.Errorf("D365 returned HTTP %d: %s", status, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("cannot parse response: %w", err)
	}

	return result, nil
}

// UpdateEntity updates an existing record.
func (c *Client) UpdateEntity(entity string, key string, data map[string]interface{}) error {
	path := fmt.Sprintf("/data/%s(%s)", entity, key)

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("cannot serialize data: %w", err)
	}

	body, status, err := c.DoRequest("PATCH", path, strings.NewReader(string(jsonData)))
	if err != nil {
		return err
	}

	if status != http.StatusOK && status != http.StatusNoContent {
		return fmt.Errorf("D365 returned HTTP %d: %s", status, string(body))
	}

	return nil
}

// DeleteEntity deletes a record.
func (c *Client) DeleteEntity(entity string, key string) error {
	path := fmt.Sprintf("/data/%s(%s)", entity, key)

	body, status, err := c.DoRequest("DELETE", path, nil)
	if err != nil {
		return err
	}

	if status != http.StatusOK && status != http.StatusNoContent {
		return fmt.Errorf("D365 returned HTTP %d: %s", status, string(body))
	}

	return nil
}