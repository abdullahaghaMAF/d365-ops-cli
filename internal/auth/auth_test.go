package auth

import (
	"testing"
	"time"
)

func TestTokenExpired(t *testing.T) {
	token := &Token{
		AccessToken: "test",
		ExpiresAt:   time.Now().Add(-1 * time.Hour),
	}
	if !token.IsExpired() {
		t.Error("expected token to be expired")
	}
}

func TestTokenNotExpired(t *testing.T) {
	token := &Token{
		AccessToken: "test",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	}
	if token.IsExpired() {
		t.Error("expected token to not be expired")
	}
}

func TestNewAuthenticatorClientCredentials(t *testing.T) {
	cfg := AuthConfig{TenantID: "tid", ClientID: "cid", ClientSecret: "secret"}
	auth, err := NewAuthenticator("client-credentials", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if auth.Method() != "client-credentials" {
		t.Errorf("expected 'client-credentials', got '%s'", auth.Method())
	}
}

func TestNewAuthenticatorDeviceCode(t *testing.T) {
	cfg := AuthConfig{TenantID: "tid", ClientID: "cid"}
	auth, err := NewAuthenticator("device-code", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if auth.Method() != "device-code" {
		t.Errorf("expected 'device-code', got '%s'", auth.Method())
	}
}

func TestNewAuthenticatorBrowser(t *testing.T) {
	cfg := AuthConfig{TenantID: "tid", ClientID: "cid"}
	auth, err := NewAuthenticator("browser", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if auth.Method() != "browser" {
		t.Errorf("expected 'browser', got '%s'", auth.Method())
	}
}

func TestNewAuthenticatorAzCLI(t *testing.T) {
	cfg := AuthConfig{}
	auth, err := NewAuthenticator("az-cli", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if auth.Method() != "az-cli" {
		t.Errorf("expected 'az-cli', got '%s'", auth.Method())
	}
}

func TestNewAuthenticatorManagedIdentity(t *testing.T) {
	cfg := AuthConfig{}
	auth, err := NewAuthenticator("managed-identity", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if auth.Method() != "managed-identity" {
		t.Errorf("expected 'managed-identity', got '%s'", auth.Method())
	}
}

func TestNewAuthenticatorInvalid(t *testing.T) {
	cfg := AuthConfig{}
	_, err := NewAuthenticator("invalid", cfg)
	if err == nil {
		t.Error("expected error for invalid auth method")
	}
}