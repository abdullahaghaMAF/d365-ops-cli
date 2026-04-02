package daemon

import "time"

// DefaultPort is the TCP port the daemon listens on.
const (
	DaemonPort  = 51365
	IdleTimeoutDuration = 30 * time.Minute
)

// RequestAction defines the supported daemon actions.
type RequestAction string

const (
	ActionOpen       RequestAction = "open"
	ActionClose      RequestAction = "close"
	ActionState      RequestAction = "state"
	ActionSet        RequestAction = "set"
	ActionClick      RequestAction = "click"
	ActionLookup     RequestAction = "lookup"
	ActionTab        RequestAction = "tab"
	ActionFilter     RequestAction = "filter"
	ActionGridSelect RequestAction = "grid-select"
	ActionGridAdd    RequestAction = "grid-add"
	ActionGridRemove RequestAction = "grid-remove"
	ActionGridData   RequestAction = "grid-data"
	ActionPing       RequestAction = "ping"
	ActionShutdown   RequestAction = "shutdown"
)

// ValidActions returns all supported daemon actions.
func ValidActions() []RequestAction {
	return []RequestAction{
		ActionOpen, ActionClose, ActionState,
		ActionSet, ActionClick, ActionLookup,
		ActionTab, ActionFilter,
		ActionGridSelect, ActionGridAdd, ActionGridRemove, ActionGridData,
		ActionPing, ActionShutdown,
	}
}

// IsValidAction checks if an action string is valid.
func IsValidAction(action string) bool {
	for _, a := range ValidActions() {
		if string(a) == action {
			return true
		}
	}
	return false
}