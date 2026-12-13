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

func claudeRDDReviewSkillPath(t *testing.T, home string) string {
	t.Helper()
	adapter, err := agents.NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(adapter.SkillsDir(home), "rdd-review", "SKILL.md")
}

func claudeODDWorkflowSkillPath(t *testing.T, home string) string {
	t.Helper()
	adapter, err := agents.NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(adapter.SkillsDir(home), "odd-workflow", "SKILL.md")
}

func writeFileMkdir(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The review lifecycle lives in the rdd-review skill and the shared review
// execution contract it loads; CLAUDE.md no longer carries a pointer, so the
// check inspects those two installed files and never reads CLAUDE.md.
func TestDoctorClaudeReviewContract(t *testing.T) {
	const claude = `["claude-code"]`
	withSkill := func(home string) {
		writeFileMkdir(t, claudeRDDReviewSkillPath(t, home), "---\nname: rdd-review\n---\n### Entry rule\n")
		writeFileMkdir(t, claudeODDWorkflowSkillPath(t, home), "---\nname: odd-workflow\n---\n### ODD protocol\n")
	}
	withContract := func(content string) func(home string) {
		return func(home string) {
			withSkill(home)
			writeFileMkdir(t, claudeContractPath(t, home), content)
		}
	}

	t.Run("warn when nothing is installed", func(t *testing.T) {
		home, line := runDoctorForClaudeContract(t, claude, nil)
		if !strings.Contains(line, "[!!]") || !strings.Contains(line, claudeRDDReviewSkillPath(t, home)) || !strings.Contains(line, "sync") {
			t.Errorf("want warn naming the rdd-review skill path and sync, got %q", line)
		}
	})
	t.Run("warn when the skill is missing and the contract is present", func(t *testing.T) {
		want, err := reviewassets.ReviewExecutionContractFor(model.AgentClaudeCode)
		if err != nil {
			t.Fatal(err)
		}
		home, line := runDoctorForClaudeContract(t, claude, func(home string) { writeFileMkdir(t, claudeContractPath(t, home), want) })
		if !strings.Contains(line, "[!!]") || !strings.Contains(line, "rdd-review") || !strings.Contains(line, claudeRDDReviewSkillPath(t, home)) || !strings.Contains(line, "sync") {
			t.Errorf("want warn naming the rdd-review skill and sync, got %q", line)
		}
	})
	t.Run("warn when the odd-workflow skill is missing", func(t *testing.T) {
		want, err := reviewassets.ReviewExecutionContractFor(model.AgentClaudeCode)
		if err != nil {
			t.Fatal(err)
		}
		home, line := runDoctorForClaudeContract(t, claude, func(home string) {
			writeFileMkdir(t, claudeRDDReviewSkillPath(t, home), "### Entry rule\n")
			writeFileMkdir(t, claudeContractPath(t, home), want)
		})
		if !strings.Contains(line, "[!!]") || !strings.Contains(line, "odd-workflow") || !strings.Contains(line, claudeODDWorkflowSkillPath(t, home)) || !strings.Contains(line, "sync") {
			t.Errorf("want warn naming the odd-workflow skill and sync, got %q", line)
		}
	})
	t.Run("warn when an installed skill is a stub without its sentinel heading", func(t *testing.T) {
		want, err := reviewassets.ReviewExecutionContractFor(model.AgentClaudeCode)
		if err != nil {
			t.Fatal(err)
		}
		for name, skillPath := range map[string]func(*testing.T, string) string{"rdd-review": claudeRDDReviewSkillPath, "odd-workflow": claudeODDWorkflowSkillPath} {
			home, line := runDoctorForClaudeContract(t, claude, func(home string) {
				writeFileMkdir(t, claudeRDDReviewSkillPath(t, home), "### Entry rule\n")
				writeFileMkdir(t, claudeODDWorkflowSkillPath(t, home), "### ODD protocol\n")
				writeFileMkdir(t, skillPath(t, home), "---\nname: "+name+"\n---\n")
				writeFileMkdir(t, claudeContractPath(t, home), want)
			})
			if !strings.Contains(line, "[!!]") || !strings.Contains(line, name) || !strings.Contains(line, skillPath(t, home)) || !strings.Contains(line, "sync") {
				t.Errorf("%s: want warn naming the stub skill and sync, got %q", name, line)
			}
		}
	})
	t.Run("a CLAUDE.md without the pointer no longer skips the check", func(t *testing.T) {
		_, line := runDoctorForClaudeContract(t, claude, func(home string) {
			if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(home, ".claude", "CLAUDE.md"), []byte("# minimal\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if strings.Contains(line, "skipped") || !strings.Contains(line, "[!!]") {
			t.Errorf("want a warn, not a skip, got %q", line)
		}
	})
	t.Run("warn on missing contract file", func(t *testing.T) {
		home, line := runDoctorForClaudeContract(t, claude, withSkill)
		if !strings.Contains(line, "[!!]") || !strings.Contains(line, claudeContractPath(t, home)) || !strings.Contains(line, "sync") {
			t.Errorf("want warn naming path and sync, got %q", line)
		}
	})
	t.Run("warn on stale file", func(t *testing.T) {
		_, line := runDoctorForClaudeContract(t, claude, withContract("old contract"))
		if !strings.Contains(line, "[!!]") || !strings.Contains(line, "out of date") || !strings.Contains(line, "sync") {
			t.Errorf("want out-of-date warn, got %q", line)
		}
	})
	t.Run("warn on directory", func(t *testing.T) {
		home, line := runDoctorForClaudeContract(t, claude, func(home string) {
			withSkill(home)
			if err := os.MkdirAll(claudeContractPath(t, home), 0o755); err != nil {
				t.Fatal(err)
			}
		})
		if !strings.Contains(line, "[!!]") || !strings.Contains(line, claudeContractPath(t, home)) || !strings.Contains(line, "sync") {
			t.Errorf("want warn naming path and sync, got %q", line)
		}
	})
	t.Run("pass when the skill and the current contract are installed", func(t *testing.T) {
		want, err := reviewassets.ReviewExecutionContractFor(model.AgentClaudeCode)
		if err != nil {
			t.Fatal(err)
		}
		home, line := runDoctorForClaudeContract(t, claude, withContract(want))
		if !strings.Contains(line, "[ok]") || !strings.Contains(line, claudeContractPath(t, home)) {
			t.Errorf("want ok naming path, got %q", line)
		}
	})
	t.Run("not registered without claude-code", func(t *testing.T) {
		_, line := runDoctorForClaudeContract(t, `["codex"]`, nil)
		if line != "" {
			t.Errorf("check must not be registered, got %q", line)
		}
	})
}
