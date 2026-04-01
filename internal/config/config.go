package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Profile holds connection details for a D365 environment.
type Profile struct {
	Name         string `json:"name"`
	Environment  string `json:"environment"`
	TenantID     string `json:"tenant_id,omitempty"`
	ClientID     string `json:"client_id,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`
	AuthMethod   string `json:"auth_method,omitempty"`
	Company      string `json:"company,omitempty"`
}

// Session holds the active connection state.
type Session struct {
	ActiveProfile string `json:"active_profile"`
	AccessToken   string `json:"access_token,omitempty"`
	ExpiresAt     string `json:"expires_at,omitempty"`
	Company       string `json:"company,omitempty"`
}

// Config is the top-level configuration.
type Config struct {
	Profiles []Profile `json:"profiles"`
	Session  Session   `json:"session"`
}

// ConfigDir returns the path to ~/.d365/
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot find home directory: %w", err)
	}
	dir := filepath.Join(home, ".d365")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("cannot create config directory: %w", err)
	}
	return dir, nil
}

// ConfigPath returns the full path to the config file.
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the config from disk. Returns empty config if file doesn't exist.
func Load() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("cannot read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid config file: %w", err)
	}
	return &cfg, nil
}

// Save writes the config to disk.
func (c *Config) Save() error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot serialize config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("cannot write config: %w", err)
	}
	return nil
}

// GetActiveProfile returns the currently active profile.
func (c *Config) GetActiveProfile() *Profile {
	for i, p := range c.Profiles {
		if p.Name == c.Session.ActiveProfile {
			return &c.Profiles[i]
		}
	}
	return nil
}

// AddProfile adds or updates a profile by name.
func (c *Config) AddProfile(p Profile) {
	for i, existing := range c.Profiles {
		if existing.Name == p.Name {
			c.Profiles[i] = p
			return
		}
	}
	c.Profiles = append(c.Profiles, p)
}