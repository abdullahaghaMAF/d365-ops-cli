package errors

import (
	"strings"
	"testing"
)

func TestNewError(t *testing.T) {
	err := New("TEST_CODE", "test message", "test suggestion")
	if err.Code != "TEST_CODE" {
		t.Errorf("expected code 'TEST_CODE', got '%s'", err.Code)
	}
	if err.Message != "test message" {
		t.Errorf("expected message 'test message', got '%s'", err.Message)
	}
}

func TestErrorString(t *testing.T) {
	err := New("CODE", "message", "suggestion")
	result := err.Error()
	if !strings.Contains(result, "CODE") {
		t.Errorf("expected error string to contain 'CODE', got '%s'", result)
	}
	if !strings.Contains(result, "suggestion") {
		t.Errorf("expected error string to contain 'suggestion', got '%s'", result)
	}
}

func TestErrorStringNoSuggestion(t *testing.T) {
	err := New("CODE", "message", "")
	result := err.Error()
	if strings.Contains(result, "suggestion") {
		t.Errorf("expected no suggestion in error string, got '%s'", result)
	}
}

func TestNotConnected(t *testing.T) {
	err := NotConnected()
	if err.Code != "NOT_CONNECTED" {
		t.Errorf("expected 'NOT_CONNECTED', got '%s'", err.Code)
	}
}

func TestTokenExpired(t *testing.T) {
	err := TokenExpired()
	if err.Code != "TOKEN_EXPIRED" {
		t.Errorf("expected 'TOKEN_EXPIRED', got '%s'", err.Code)
	}
}

func TestEntityNotFound(t *testing.T) {
	err := EntityNotFound("CustomersV3")
	if !strings.Contains(err.Message, "CustomersV3") {
		t.Errorf("expected message to contain entity name, got '%s'", err.Message)
	}
}

func TestInvalidJSON(t *testing.T) {
	err := InvalidJSON("unexpected token")
	if !strings.Contains(err.Message, "unexpected token") {
		t.Errorf("expected message to contain detail, got '%s'", err.Message)
	}
}

func TestDaemonNotRunning(t *testing.T) {
	err := DaemonNotRunning()
	if err.Code != "DAEMON_NOT_RUNNING" {
		t.Errorf("expected 'DAEMON_NOT_RUNNING', got '%s'", err.Code)
	}
}