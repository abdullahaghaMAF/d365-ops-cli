package cmd

import (
	"testing"
)

func TestGenerateAgentPrompt(t *testing.T) {
	prompt := generateAgentPrompt()
	if prompt == "" {
		t.Error("expected non-empty prompt")
	}
}