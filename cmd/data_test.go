package cmd

import (
	"testing"
)

func TestDataCommandExists(t *testing.T) {
	found := false
	for _, c := range rootCmd.Commands() {
		if c.Use == "data" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected data command to be registered")
	}
}

func TestDataSubcommands(t *testing.T) {
	expected := []string{"find", "find-type", "metadata", "create", "update", "delete"}
	for _, name := range expected {
		found := false
		for _, c := range dataCmd.Commands() {
			if c.Name() == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected data subcommand '%s' to exist", name)
		}
	}
}