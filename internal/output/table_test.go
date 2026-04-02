package output

import (
	"testing"
)

func TestMapSliceToTableEmpty(t *testing.T) {
	headers, rows := MapSliceToTable(nil)
	if headers != nil {
		t.Error("expected nil headers for empty input")
	}
	if rows != nil {
		t.Error("expected nil rows for empty input")
	}
}

func TestMapSliceToTable(t *testing.T) {
	items := []map[string]interface{}{
		{"Name": "Test", "Id": "001"},
		{"Name": "Test2", "Id": "002"},
	}

	headers, rows := MapSliceToTable(items)
	if len(headers) != 2 {
		t.Errorf("expected 2 headers, got %d", len(headers))
	}
	if len(rows) != 2 {
		t.Errorf("expected 2 rows, got %d", len(rows))
	}
}

func TestRenderTableNoError(t *testing.T) {
	headers := []string{"Name", "Id"}
	rows := [][]string{{"Test", "001"}, {"Test2", "002"}}
	// Should not panic
	RenderTable(headers, rows)
}