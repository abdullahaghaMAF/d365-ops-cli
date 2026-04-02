package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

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