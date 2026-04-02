package daemon

import (
	"testing"
)

func TestNewServer(t *testing.T) {
	s := NewServer(51365)
	if s.Port != 51365 {
		t.Errorf("expected port 51365, got %d", s.Port)
	}
	if s.sessions == nil {
		t.Error("expected sessions map to be initialized")
	}
}

func TestHandleRequestPing(t *testing.T) {
	s := NewServer(51365)
	resp := s.handleRequest(DaemonRequest{Action: "ping"})
	if !resp.Success {
		t.Error("expected ping to succeed")
	}
}

func TestHandleRequestOpenClose(t *testing.T) {
	s := NewServer(51365)

	// Open
	resp := s.handleRequest(DaemonRequest{Action: "open", Form: "CustTable"})
	if !resp.Success {
		t.Errorf("expected open to succeed: %s", resp.Error)
	}

	// State
	resp = s.handleRequest(DaemonRequest{Action: "state", Form: "CustTable"})
	if !resp.Success {
		t.Errorf("expected state to succeed: %s", resp.Error)
	}

	// Close
	resp = s.handleRequest(DaemonRequest{Action: "close", Form: "CustTable"})
	if !resp.Success {
		t.Errorf("expected close to succeed: %s", resp.Error)
	}
}

func TestHandleRequestSetField(t *testing.T) {
	s := NewServer(51365)
	s.handleRequest(DaemonRequest{Action: "open", Form: "CustTable"})

	resp := s.handleRequest(DaemonRequest{Action: "set", Form: "CustTable", Field: "Name", Value: "Test"})
	if !resp.Success {
		t.Errorf("expected set to succeed: %s", resp.Error)
	}
}

func TestHandleRequestInvalidAction(t *testing.T) {
	s := NewServer(51365)
	resp := s.handleRequest(DaemonRequest{Action: "invalid"})
	if resp.Success {
		t.Error("expected invalid action to fail")
	}
}

func TestHandleRequestFormNotOpen(t *testing.T) {
	s := NewServer(51365)
	resp := s.handleRequest(DaemonRequest{Action: "close", Form: "NotOpen"})
	if resp.Success {
		t.Error("expected close on non-open form to fail")
	}
}