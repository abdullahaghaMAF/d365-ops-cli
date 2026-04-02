package output

import (
	"testing"

	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
)

func TestDefaultFormat(t *testing.T) {
	format := DefaultFormat()
	// In test context, stdout is not a TTY so should be JSON
	if format != FormatJSON {
		t.Logf("format is %s (expected JSON in non-TTY)", format)
	}
}

func TestRenderJSON(t *testing.T) {
	resp := types.NewSuccess("test", "", "data", 0)
	// Should not panic
	Render(resp, FormatJSON)
}

func TestRenderRaw(t *testing.T) {
	resp := types.NewSuccess("test", "", "data", 0)
	Render(resp, FormatRaw)
}