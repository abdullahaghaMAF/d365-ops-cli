package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"golang.org/x/term"
)

// Format represents the output format.
type Format string

const (
	FormatJSON  Format = "json"
	FormatTable Format = "table"
	FormatCSV   Format = "csv"
	FormatRaw   Format = "raw"
)

// IsTTY checks if stdout is a terminal.
func IsTTY() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}

// DefaultFormat returns JSON if piped, table if interactive.
func DefaultFormat() Format {
	if IsTTY() {
		return FormatTable
	}
	return FormatJSON
}

// Render outputs the response in the specified format.
func Render(resp types.Response, format Format) {
	switch format {
	case FormatJSON:
		renderJSON(resp)
	case FormatTable:
		renderTable(resp)
	case FormatCSV:
		renderCSV(resp)
	case FormatRaw:
		renderRaw(resp)
	default:
		renderJSON(resp)
	}
}

func renderJSON(resp types.Response) {
	data, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
		return
	}
	fmt.Println(string(data))
}

func renderTable(resp types.Response) {
	if !resp.Success {
		fmt.Fprintf(os.Stderr, "ERROR [%s]: %s\n", resp.Error.Code, resp.Error.Message)
		if resp.Error.Suggestion != "" {
			fmt.Fprintf(os.Stderr, "  Suggestion: %s\n", resp.Error.Suggestion)
		}
		return
	}

	// If data is a slice of maps, render as table
	items, ok := toMapSlice(resp.Data)
	if !ok || len(items) == 0 {
		// Fallback to JSON for non-tabular data
		renderJSON(resp)
		return
	}

	// Collect headers from first item
	headers := make([]string, 0)
	for k := range items[0] {
		headers = append(headers, k)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	// Print header
	fmt.Fprintln(w, strings.Join(headers, "\t"))
	fmt.Fprintln(w, strings.Repeat("---\t", len(headers)))

	// Print rows
	for _, item := range items {
		values := make([]string, len(headers))
		for i, h := range headers {
			values[i] = fmt.Sprintf("%v", item[h])
		}
		fmt.Fprintln(w, strings.Join(values, "\t"))
	}
	w.Flush()
}

func renderCSV(resp types.Response) {
	items, ok := toMapSlice(resp.Data)
	if !ok || len(items) == 0 {
		renderJSON(resp)
		return
	}

	headers := make([]string, 0)
	for k := range items[0] {
		headers = append(headers, k)
	}

	fmt.Println(strings.Join(headers, ","))
	for _, item := range items {
		values := make([]string, len(headers))
		for i, h := range headers {
			values[i] = fmt.Sprintf("%v", item[h])
		}
		fmt.Println(strings.Join(values, ","))
	}
}

func renderRaw(resp types.Response) {
	data, _ := json.Marshal(resp.Data)
	fmt.Println(string(data))
}

// toMapSlice tries to convert interface{} to []map[string]interface{}
func toMapSlice(data interface{}) ([]map[string]interface{}, bool) {
	switch v := data.(type) {
	case []map[string]interface{}:
		return v, true
	case []interface{}:
		result := make([]map[string]interface{}, 0, len(v))
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				result = append(result, m)
			}
		}
		if len(result) == len(v) {
			return result, true
		}
	}
	return nil, false
}