package cmd

import (
	"testing"
)

func TestQuickstartCommandExists(t *testing.T) {
	found := false
	for _, c := range rootCmd.Commands() {
		if c.Use == "quickstart" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected quickstart command to be registered")
	}
}