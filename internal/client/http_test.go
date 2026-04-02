package client

import (
	"testing"
	"time"
)

func TestDefaultRetryConfig(t *testing.T) {
	cfg := DefaultRetryConfig()
	if cfg.MaxRetries != 3 {
		t.Errorf("expected 3 retries, got %d", cfg.MaxRetries)
	}
	if cfg.BaseDelay != 1*time.Second {
		t.Errorf("expected 1s delay, got %v", cfg.BaseDelay)
	}
}

func TestClientStruct(t *testing.T) {
	c := &Client{
		BaseURL: "https://test.operations.dynamics.com",
		Token:   "test-token",
		Company: "USMF",
	}
	if c.BaseURL != "https://test.operations.dynamics.com" {
		t.Errorf("unexpected BaseURL: %s", c.BaseURL)
	}
	if c.Token != "test-token" {
		t.Errorf("unexpected Token: %s", c.Token)
	}
	if c.Company != "USMF" {
		t.Errorf("unexpected Company: %s", c.Company)
	}
}