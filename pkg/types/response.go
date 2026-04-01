package types

import "time"

// Response is the standard output structure for every CLI command.
type Response struct {
	Success   bool        `json:"success"`
	Command   string      `json:"command"`
	Entity    string      `json:"entity,omitempty"`
	Count     int         `json:"count,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Error     *ErrorInfo  `json:"error,omitempty"`
	Timestamp string      `json:"timestamp"`
}

// ErrorInfo holds structured error details with suggestions.
type ErrorInfo struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
}

// NewSuccess creates a success response.
func NewSuccess(command string, entity string, data interface{}, count int) Response {
	return Response{
		Success:   true,
		Command:   command,
		Entity:    entity,
		Count:     count,
		Data:      data,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// NewError creates an error response.
func NewError(command string, code string, message string, suggestion string) Response {
	return Response{
		Success: false,
		Command: command,
		Error: &ErrorInfo{
			Code:       code,
			Message:    message,
			Suggestion: suggestion,
		},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}