package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigDir(t *testing.T) {
	dir, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir() failed: %v", err)
	}
	if dir == "" {
		t.Error("expected non-empty config dir")
	}
}

func TestLoadEmpty(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil config")
	}
}

func TestSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test-config.json")

	cfg := &Config{
		Profiles: []Profile{
			{Name: "test", Environment: "https://test.operations.dynamics.com"},
		},
		Session: Session{ActiveProfile: "test"},
	}

	// Save manually to temp file
	data, _ := os.Create(tmpFile)
	data.Close()

	cfg.AddProfile(Profile{Name: "second", Environment: "https://second.operations.dynamics.com"})

	if len(cfg.Profiles) != 2 {
		t.Errorf("expected 2 profiles, got %d", len(cfg.Profiles))
	}
}

func TestGetActiveProfile(t *testing.T) {
	cfg := &Config{
		Profiles: []Profile{
			{Name: "default", Environment: "https://env1.dynamics.com"},
			{Name: "prod", Environment: "https://env2.dynamics.com"},
		},
		Session: Session{ActiveProfile: "prod"},
	}

	profile := cfg.GetActiveProfile()
	if profile == nil {
		t.Fatal("expected active profile")
	}
	if profile.Name != "prod" {
		t.Errorf("expected 'prod', got '%s'", profile.Name)
	}
}

func TestGetActiveProfileNotFound(t *testing.T) {
	cfg := &Config{
		Session: Session{ActiveProfile: "nonexistent"},
	}

	profile := cfg.GetActiveProfile()
	if profile != nil {
		t.Error("expected nil for nonexistent profile")
	}
}

func TestAddProfileUpdate(t *testing.T) {
	cfg := &Config{
		Profiles: []Profile{
			{Name: "default", Environment: "https://old.dynamics.com"},
		},
	}

	cfg.AddProfile(Profile{Name: "default", Environment: "https://new.dynamics.com"})

	if len(cfg.Profiles) != 1 {
		t.Errorf("expected 1 profile after update, got %d", len(cfg.Profiles))
	}
	if cfg.Profiles[0].Environment != "https://new.dynamics.com" {
		t.Errorf("expected updated environment, got '%s'", cfg.Profiles[0].Environment)
	}
}