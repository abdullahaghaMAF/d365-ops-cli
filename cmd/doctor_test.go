package cmd

import (
	"testing"
)

func TestIndexOf(t *testing.T) {
	if indexOf("hello/world", "/") != 5 {
		t.Error("expected index 5")
	}
	if indexOf("helloworld", "/") != -1 {
		t.Error("expected -1 for not found")
	}
}