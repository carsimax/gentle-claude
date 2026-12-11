package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/components/reviewassets"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

const claudeReviewContractCheckName = "claude:review_contract"

// runDoctorForClaudeContract runs RunDoctor against a temp home whose state
// lists the given agents. setup may seed files under home first. It returns
// the home and the check's report line ("" when the check is absent).
func runDoctorForClaudeContract(t *testing.T, agentsJSON string, setup func(home string)) (home, line string) {
	t.Helper()
	stubDoctorToolProbe(t)
	setStdioProbeForTest(t, nil)
	t.Setenv(engramHealthEnvVar, "")
	origHome, origDirs, origAvail := osUserHomeDirDoctor, pathDirsFn, availableBytesFn
	t.Cleanup(func() { osUserHomeDirDoctor, pathDirsFn, availableBytesFn = origHome, origDirs, origAvail })

	home = t.TempDir()
	t.Setenv("HOME", home)
	osUserHomeDirDoctor = func() (string, error) { return home, nil }
	pathDirsFn = func() []string { return nil }
	availableBytesFn = func(string) (int64, error) { return 1024 * 1024 * 1024, nil }
	if err := os.MkdirAll(filepath.Join(home, ".gentle-ai"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".gentle-ai", "state.json"), []byte(`{"installed_agents":`+agentsJSON+`}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if setup != nil {
		setup(home)
	}
	var out bytes.Buffer
	if err := RunDoctor(context.Background(), &out); err != nil {
		t.Fatalf("RunDoctor: %v", err)
	}
	for _, l := range strings.Split(out.String(), "\n") {
		if strings.Contains(l, claudeReviewContractCheckName) {
			line = l
		}
	}
	return home, line
}

func claudeContractPath(t *testing.T, home string) string {
	t.Helper()
	adapter, err := agents.NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	path := reviewassets.ReviewExecutionContractPath(home, adapter)
	if path == "" {
		t.Fatal("empty contract path")
	}
	return path
}

func writeClaudeMD(t *testing.T, home, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".claude", "CLAUDE.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDoctorClaudeReviewContract(t *testing.T) {
	const pointer = "Before review, read `_shared/review-execution-contract.md` from the skills directory.\n"
	const claude = `["claude-code"]`
	withPointer := func(home string) { writeClaudeMD(t, home, pointer) }
	writeContract := func(content string) func(home string) {
		return func(home string) {
			withPointer(home)
			path := claudeContractPath(t, home)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	t.Run("skipped without pointer", func(t *testing.T) {
		_, line := runDoctorForClaudeContract(t, claude, func(home string) { writeClaudeMD(t, home, "# no review pointer\n") })
		if !strings.Contains(line, "[ok]") || !strings.Contains(line, "skipped") {
			t.Errorf("want ok+skipped, got %q", line)
		}
	})
	t.Run("skipped without CLAUDE.md", func(t *testing.T) {
		_, line := runDoctorForClaudeContract(t, claude, nil)
		if !strings.Contains(line, "[ok]") || !strings.Contains(line, "skipped") {
			t.Errorf("want ok+skipped, got %q", line)
		}
	})
	t.Run("warn on missing file", func(t *testing.T) {
		home, line := runDoctorForClaudeContract(t, claude, withPointer)
		if !strings.Contains(line, "[!!]") || !strings.Contains(line, claudeContractPath(t, home)) || !strings.Contains(line, "sync") {
			t.Errorf("want warn naming path and sync, got %q", line)
		}
	})
	t.Run("warn on stale file", func(t *testing.T) {
		_, line := runDoctorForClaudeContract(t, claude, writeContract("old contract"))
		if !strings.Contains(line, "[!!]") || !strings.Contains(line, "out of date") || !strings.Contains(line, "sync") {
			t.Errorf("want out-of-date warn, got %q", line)
		}
	})
	t.Run("warn on directory", func(t *testing.T) {
		home, line := runDoctorForClaudeContract(t, claude, func(home string) {
			withPointer(home)
			if err := os.MkdirAll(claudeContractPath(t, home), 0o755); err != nil {
				t.Fatal(err)
			}
		})
		if !strings.Contains(line, "[!!]") || !strings.Contains(line, claudeContractPath(t, home)) || !strings.Contains(line, "sync") {
			t.Errorf("want warn naming path and sync, got %q", line)
		}
	})
	t.Run("pass when current", func(t *testing.T) {
		want, err := reviewassets.ReviewExecutionContractFor(model.AgentClaudeCode)
		if err != nil {
			t.Fatal(err)
		}
		home, line := runDoctorForClaudeContract(t, claude, writeContract(want))
		if !strings.Contains(line, "[ok]") || !strings.Contains(line, claudeContractPath(t, home)) {
			t.Errorf("want ok naming path, got %q", line)
		}
	})
	t.Run("not registered without claude-code", func(t *testing.T) {
		_, line := runDoctorForClaudeContract(t, `["codex"]`, withPointer)
		if line != "" {
			t.Errorf("check must not be registered, got %q", line)
		}
	})
}
