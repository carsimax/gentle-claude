package app

import (
	"bytes"
	"strings"
	"testing"
)

// TestShellCommandRemoved pins that the gentle-shell command no longer exists.
func TestShellCommandRemoved(t *testing.T) {
	for _, args := range [][]string{{"shell"}, {"shell", "install"}} {
		var buf bytes.Buffer
		err := RunArgs(args, &buf)
		if err == nil {
			t.Fatalf("RunArgs(%v) error = nil, want unknown command", args)
		}
		if !strings.Contains(err.Error(), `unknown command "shell"`) {
			t.Fatalf("RunArgs(%v) error = %q, want it to contain %q", args, err.Error(), `unknown command "shell"`)
		}
	}
}
