package cmd

import (
	"testing"
)

func TestExtractXMLAttr(t *testing.T) {
	line := `<Action Name="PostJournal" IsBound="true">`
	name := extractXMLAttr(line, "Name")
	if name != "PostJournal" {
		t.Errorf("expected 'PostJournal', got '%s'", name)
	}
}

func TestExtractXMLAttrNotFound(t *testing.T) {
	line := `<Action IsBound="true">`
	name := extractXMLAttr(line, "Name")
	if name != "" {
		t.Errorf("expected empty string, got '%s'", name)
	}
}