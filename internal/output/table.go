package output

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

// RenderTable outputs data as a formatted table.
func RenderTable(headers []string, rows [][]string) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	// Header
	fmt.Fprintln(w, strings.Join(headers, "\t"))

	// Separator
	sep := make([]string, len(headers))
	for i := range sep {
		sep[i] = "---"
	}
	fmt.Fprintln(w, strings.Join(sep, "\t"))

	// Rows
	for _, row := range rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}

	w.Flush()
}

// MapSliceToTable converts a slice of maps to headers and rows for table rendering.
func MapSliceToTable(items []map[string]interface{}) ([]string, [][]string) {
	if len(items) == 0 {
		return nil, nil
	}

	// Collect headers from first item
	headers := make([]string, 0)
	for k := range items[0] {
		headers = append(headers, k)
	}

	// Build rows
	rows := make([][]string, len(items))
	for i, item := range items {
		row := make([]string, len(headers))
		for j, h := range headers {
			row[j] = fmt.Sprintf("%v", item[h])
		}
		rows[i] = row
	}

	return headers, rows
}