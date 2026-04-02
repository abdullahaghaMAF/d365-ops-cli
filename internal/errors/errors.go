package errors

import "fmt"

// D365Error is a structured error with code, message, and suggestion.
type D365Error struct {
	Code       string
	Message    string
	Suggestion string
}

func (e *D365Error) Error() string {
	if e.Suggestion != "" {
		return fmt.Sprintf("[%s] %s (suggestion: %s)", e.Code, e.Message, e.Suggestion)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// New creates a new D365Error.
func New(code, message, suggestion string) *D365Error {
	return &D365Error{
		Code:       code,
		Message:    message,
		Suggestion: suggestion,
	}
}

// NotConnected returns a standard not-connected error.
func NotConnected() *D365Error {
	return New("NOT_CONNECTED", "No active connection", "Use: d365 connect <environment-url> to connect")
}

// TokenExpired returns a token-expired error.
func TokenExpired() *D365Error {
	return New("TOKEN_EXPIRED", "Access token has expired", "Use: d365 connect to re-authenticate")
}

// EntityNotFound returns an entity-not-found error.
func EntityNotFound(entity string) *D365Error {
	return New("ENTITY_NOT_FOUND",
		fmt.Sprintf("Entity '%s' not found", entity),
		"Use: d365 data find-type <search> to discover entity names")
}

// MissingRequiredField returns a missing-field error.
func MissingRequiredField(field string) *D365Error {
	return New("MISSING_FIELD",
		fmt.Sprintf("Required field '%s' is missing", field),
		"Use: d365 data metadata <entity> --keys to see required fields")
}

// InvalidJSON returns an invalid JSON error.
func InvalidJSON(detail string) *D365Error {
	return New("INVALID_JSON", fmt.Sprintf("Invalid JSON: %s", detail), "Ensure the --body value is valid JSON")
}

// HTTPError returns an HTTP error from D365.
func HTTPError(status int, body string) *D365Error {
	return New("HTTP_ERROR",
		fmt.Sprintf("D365 returned HTTP %d: %s", status, body),
		"Check your request and connection")
}

// DaemonNotRunning returns a daemon error.
func DaemonNotRunning() *D365Error {
	return New("DAEMON_NOT_RUNNING",
		"Form daemon is not running",
		"Start with: d365 daemon start")
}