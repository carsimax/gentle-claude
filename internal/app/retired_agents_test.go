package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/app"
)

func TestRetiredAgentsAreRejectedBeforeAnyWrite(t *testing.T) {
	const want = "unsupported runtime: only claude-code is supported"
	for _, agent := range []string{"pi", "opencode", "codex", "conductor"} {
		t.Run(agent, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("GENTLE_AI_HOME", home)
			var out bytes.Buffer
			err := app.RunArgs([]string{"install", "--agent", agent, "--preset", "minimal"}, &out)
			if err == nil {
				t.Fatalf("install --agent %s succeeded, want error containing %q", agent, want)
			}
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("error = %q, want it to contain %q", err.Error(), want)
			}
			var found []string
			_ = filepath.Walk(home, func(p string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() && info.Name() == "state.json" {
					found = append(found, p)
				}
				return nil
			})
			if len(found) != 0 {
				t.Fatalf("rejected install wrote state: %v", found)
			}
		})
	}
}
