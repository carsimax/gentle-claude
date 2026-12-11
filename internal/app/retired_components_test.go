package app_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/app"
)

func TestRetiredComponentsAreRejected(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"gga component", []string{"install", "--agent", "claude-code", "--component", "gga", "--dry-run"}, `unsupported component "gga"`},
		{"opencode-gentle-logo components", []string{"install", "--agent", "claude-code", "--components", "opencode-gentle-logo", "--dry-run"}, `unsupported component "opencode-gentle-logo"`},
		{"uninstall opencode-plugin", []string{"uninstall", "opencode-plugin", "gentle-logo", "--yes"}, `unexpected uninstall argument "opencode-plugin"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			var out bytes.Buffer
			err := app.RunArgs(tt.args, &out)
			if err == nil {
				t.Fatalf("RunArgs(%v) succeeded, want error containing %q", tt.args, tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("RunArgs(%v) error = %q, want it to contain %q", tt.args, err.Error(), tt.want)
			}
		})
	}
}
