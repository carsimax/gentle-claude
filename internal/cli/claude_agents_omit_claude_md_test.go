package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// A Claude Code install gives the read-only agents omitClaudeMd and leaves the
// writers loading CLAUDE.md.
func TestInstallClaudeAgentsOmitClaudeMdOnlyForReadOnly(t *testing.T) {
	home := t.TempDir()
	selection := model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}}
	runInstallInjectionSteps(t, newTestInstallRuntime(t, home, selection))

	dir := filepath.Join(home, ".claude", "agents")
	for name, want := range map[string]bool{
		"gentle-ai-explore.md": true, "gentle-ai-verify.md": true, "jd-judge-a.md": true, "jd-judge-b.md": true,
		"review-risk.md": true, "review-resilience.md": true, "review-readability.md": true,
		"review-reliability.md": true, "review-refuter.md": true,
		"gentle-ai-worker.md": false, "jd-fix-agent.md": false,
	} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("%s not installed: %v", name, err)
		}
		end := strings.Index(string(raw), "\n---\n")
		if end < 0 {
			t.Fatalf("%s frontmatter malformed", name)
		}
		if got := strings.Contains(string(raw[:end])+"\n", "\nomitClaudeMd: true\n"); got != want {
			t.Errorf("%s omitClaudeMd = %v, want %v", name, got, want)
		}
	}
}
