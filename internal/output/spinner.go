package output

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// Spinner shows a simple TTY-only spinner for long-running operations.
type Spinner struct {
	message string
	done    chan struct{}
	mu      sync.Mutex
	active  bool
}

// NewSpinner creates a spinner with a message.
func NewSpinner(message string) *Spinner {
	return &Spinner{
		message: message,
		done:    make(chan struct{}),
	}
}

// Start begins the spinner animation (only in TTY mode).
func (s *Spinner) Start() {
	if !IsTTY() {
		return
	}

	s.mu.Lock()
	s.active = true
	s.mu.Unlock()

	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	go func() {
		i := 0
		for {
			select {
			case <-s.done:
				fmt.Fprintf(os.Stderr, "\r%s\r", clearLine(len(s.message)+5))
				return
			default:
				fmt.Fprintf(os.Stderr, "\r%s %s", frames[i%len(frames)], s.message)
				i++
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()
}

// Stop ends the spinner animation.
func (s *Spinner) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.active {
		return
	}

	s.active = false
	close(s.done)
}

// StopWithMessage ends the spinner and prints a final message.
func (s *Spinner) StopWithMessage(msg string) {
	s.Stop()
	if IsTTY() {
		fmt.Fprintln(os.Stderr, msg)
	}
}

func clearLine(length int) string {
	spaces := ""
	for i := 0; i < length; i++ {
		spaces += " "
	}
	return spaces
}