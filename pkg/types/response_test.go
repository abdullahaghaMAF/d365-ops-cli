package types

import (
	"testing"
)

func TestNewSuccess(t *testing.T) {
	resp := NewSuccess("test", "Entity", "data", 1)
	if !resp.Success {
		t.Error("expected success to be true")
	}
	if resp.Command != "test" {
		t.Errorf("expected command 'test', got '%s'", resp.Command)
	}
	if resp.Entity != "Entity" {
		t.Errorf("expected entity 'Entity', got '%s'", resp.Entity)
	}
	if resp.Count != 1 {
		t.Errorf("expected count 1, got %d", resp.Count)
	}
	if resp.Timestamp == "" {
		t.Error("expected timestamp to be set")
	}
}

func TestNewError(t *testing.T) {
	resp := NewError("test", "ERR_CODE", "something failed", "try again")
	if resp.Success {
		t.Error("expected success to be false")
	}
	if resp.Error == nil {
		t.Fatal("expected error to be set")
	}
	if resp.Error.Code != "ERR_CODE" {
		t.Errorf("expected code 'ERR_CODE', got '%s'", resp.Error.Code)
	}
	if resp.Error.Message != "something failed" {
		t.Errorf("expected message 'something failed', got '%s'", resp.Error.Message)
	}
	if resp.Error.Suggestion != "try again" {
		t.Errorf("expected suggestion 'try again', got '%s'", resp.Error.Suggestion)
	}
}