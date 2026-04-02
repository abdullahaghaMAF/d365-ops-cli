package output

import (
	"os"

	"golang.org/x/term"
)

// TerminalWidth returns the width of the terminal, or 80 if not a TTY.
func TerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 80
	}
	return width
}

// IsStdinPiped returns true if stdin is being piped (not interactive).
func IsStdinPiped() bool {
	stat, _ := os.Stdin.Stat()
	return (stat.Mode() & os.ModeCharDevice) == 0
}

// IsStdoutPiped returns true if stdout is being piped.
func IsStdoutPiped() bool {
	return !IsTTY()
}