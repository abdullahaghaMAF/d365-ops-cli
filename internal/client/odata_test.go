package client

import (
	"encoding/json"
	"testing"
)

func TestODataResponseParsing(t *testing.T) {
	raw := `{"value":[{"Name":"Test","Id":"001"}],"@odata.count":1}`

	var resp ODataResponse
	err := json.Unmarshal([]byte(raw), &resp)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if len(resp.Value) != 1 {
		t.Errorf("expected 1 value, got %d", len(resp.Value))
	}
	if resp.Count != 1 {
		t.Errorf("expected count 1, got %d", resp.Count)
	}
	if resp.Value[0]["Name"] != "Test" {
		t.Errorf("expected Name 'Test', got '%v'", resp.Value[0]["Name"])
	}
}

func TestODataResponseEmpty(t *testing.T) {
	raw := `{"value":[]}`

	var resp ODataResponse
	err := json.Unmarshal([]byte(raw), &resp)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if len(resp.Value) != 0 {
		t.Errorf("expected 0 values, got %d", len(resp.Value))
	}
}