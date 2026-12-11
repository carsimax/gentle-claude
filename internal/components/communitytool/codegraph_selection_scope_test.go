package communitytool

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/state"
)

// selectClaude builds a home with Claude Code installed and selected.
func selectClaude(t *testing.T) (home, claudePrompt string) {
	t.Helper()
	home = t.TempDir()
	claudePrompt = filepath.Join(home, ".claude", "CLAUDE.md")
	mustWrite(t, claudePrompt, "user claude instructions\n")
	if err := state.Write(home, state.InstallState{
		InstalledAgents: []string{string(model.AgentClaudeCode)},
	}); err != nil {
		t.Fatalf("state.Write: %v", err)
	}
	return home, claudePrompt
}

func TestInjectCodeGraphGuidanceWritesSelectedClaude(t *testing.T) {
	home, claudePrompt := selectClaude(t)

	result, err := InjectCodeGraphGuidance(home)
	if err != nil {
		t.Fatalf("InjectCodeGraphGuidance() error = %v", err)
	}
	if !slices.Equal(result.Files, []string{claudePrompt}) {
		t.Errorf("InjectCodeGraphGuidance() files = %v, want [%s]", result.Files, claudePrompt)
	}
	content, err := os.ReadFile(claudePrompt)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", claudePrompt, err)
	}
	if !strings.Contains(string(content), "## CodeGraph") {
		t.Errorf("guidance missing from Claude prompt:\n%s", content)
	}
}

// TestCodeGraphPathSetsCoverClaudePromptAndMCPConfig pins that the write scope
// is the Claude prompt and the backup scope also covers the Claude MCP config.
func TestCodeGraphPathSetsCoverClaudePromptAndMCPConfig(t *testing.T) {
	home, claudePrompt := selectClaude(t)

	if !slices.Contains(CodeGraphGuidancePaths(home), claudePrompt) {
		t.Errorf("CodeGraphGuidancePaths() = %v, want %q", CodeGraphGuidancePaths(home), claudePrompt)
	}
	managed := CodeGraphManagedPaths(home)
	for _, wanted := range []string{claudePrompt, filepath.Join(home, ".claude.json")} {
		if !slices.Contains(managed, wanted) {
			t.Errorf("CodeGraphManagedPaths() = %v, must back up %q", managed, wanted)
		}
	}
}
