package auth

import (
	"fmt"
	"time"
)

// Token holds an OAuth2 access token.
type Token struct {
	AccessToken string    `json:"access_token"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// IsExpired checks if the token has expired.
func (t *Token) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

// Authenticator is the interface all auth methods implement.
type Authenticator interface {
	Authenticate(resource string) (*Token, error)
	Method() string
}

// AuthConfig holds credentials needed for authentication.
type AuthConfig struct {
	TenantID     string
	ClientID     string
	ClientSecret string
	Resource     string // D365 environment URL
}

// NewAuthenticator creates the right authenticator based on method name.
// NewAuthenticator creates the right authenticator based on method name.
func NewAuthenticator(method string, cfg AuthConfig) (Authenticator, error) {
	switch method {
	case "client-credentials":
		return &ClientCredentialsAuth{Config: cfg}, nil
	case "device-code":
		return &DeviceCodeAuth{Config: cfg}, nil
	case "browser":
		return &BrowserAuth{Config: cfg}, nil
	case "az-cli":
		return &AzCLIAuth{Config: cfg}, nil
	case "managed-identity":
		return &ManagedIdentityAuth{Config: cfg}, nil
	default:
		return nil, fmt.Errorf("unsupported auth method: %s (supported: client-credentials, device-code, browser, az-cli, managed-identity)", method)
	}
}