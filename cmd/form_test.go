package cmd

import (
	"testing"
)

func TestFormCommandExists(t *testing.T) {
	found := false
	for _, c := range rootCmd.Commands() {
		if c.Use == "form" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected form command to be registered")
	}
}

func TestFormSubcommands(t *testing.T) {
	expected := []string{"open", "close", "state", "set", "click", "lookup", "tab", "filter", "grid-select", "grid-add", "grid-remove", "grid-data"}
	for _, name := range expected {
		found := false
		for _, c := range formCmd.Commands() {
			if c.Name() == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected form subcommand '%s' to exist", name)
		}
	}
}