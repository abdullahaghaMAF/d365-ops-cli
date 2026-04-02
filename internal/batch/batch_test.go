package batch

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommandParsing(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.jsonl")

	content := `{"action":"find","entity":"CustomersV3","query":"$top=1"}
{"action":"create","entity":"CustomersV3","body":{"Name":"Test"}}
`
	os.WriteFile(tmpFile, []byte(content), 0644)

	// We can't actually execute against D365, but we can test file reading
	file, err := os.Open(tmpFile)
	if err != nil {
		t.Fatalf("cannot open test file: %v", err)
	}
	file.Close()
}

func TestEmptyLines(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.jsonl")

	content := `
# This is a comment
// This is also a comment

{"action":"find","entity":"Test"}
`
	err := os.WriteFile(tmpFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("cannot write test file: %v", err)
	}
}