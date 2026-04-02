package daemon

import (
	"testing"
)

func TestIsValidAction(t *testing.T) {
	validActions := []string{"open", "close", "state", "set", "click", "lookup", "tab", "filter", "grid-select", "grid-add", "grid-remove", "grid-data", "ping", "shutdown"}

	for _, action := range validActions {
		if !IsValidAction(action) {
			t.Errorf("expected '%s' to be valid", action)
		}
	}
}

func TestIsValidActionInvalid(t *testing.T) {
	if IsValidAction("invalid-action") {
		t.Error("expected 'invalid-action' to be invalid")
	}
}

func TestValidActionsCount(t *testing.T) {
	actions := ValidActions()
	if len(actions) != 14 {
		t.Errorf("expected 14 valid actions, got %d", len(actions))
	}
}