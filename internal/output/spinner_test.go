package output

import (
	"testing"
)

func TestNewSpinner(t *testing.T) {
	s := NewSpinner("loading")
	if s.message != "loading" {
		t.Errorf("expected message 'loading', got '%s'", s.message)
	}
	if s.active {
		t.Error("spinner should not be active before start")
	}
}

func TestSpinnerStartStopNonTTY(t *testing.T) {
	s := NewSpinner("test")
	s.Start() // Should be no-op in non-TTY (test environment)
	s.Stop()  // Should not panic
}

func TestSpinnerStopWithMessage(t *testing.T) {
	s := NewSpinner("test")
	s.Start()
	s.StopWithMessage("done") // Should not panic
}

func TestSpinnerDoubleStop(t *testing.T) {
	s := NewSpinner("test")
	s.Start()
	s.Stop()
	s.Stop() // Should not panic on double stop
}