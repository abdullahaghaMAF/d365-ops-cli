package cmd

import (
	"testing"
)

func TestPromptCommandExists(t *testing.T) {
	found := false
	for _, c := range rootCmd.Commands() {
		if c.Use == "prompt" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected prompt command to be registered")
	}
}