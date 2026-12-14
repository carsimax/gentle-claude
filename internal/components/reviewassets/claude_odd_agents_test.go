package reviewassets_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/assets"
	"github.com/carsimax/gentle-claude/v5/internal/components/reviewassets"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// The Claude model picker's ODD worker rows must reach real named agents, so
// the selected model holds even when the orchestrator omits Agent `model`.
func TestClaudeODDAgentsCarryPickerAssignments(t *testing.T) {
	adapter, err := agents.NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	opts := reviewassets.InstallOptions{ClaudePhaseAssignments: map[string]model.ClaudePhaseAssignment{
		"odd-explorer": {Model: model.ClaudeModelHaiku, Effort: model.ClaudeEffortDefault},
		"odd-worker":   {Model: model.ClaudeModelOpus, Effort: model.ClaudeEffortHigh},
		"odd-verify":   {Model: model.ClaudeModelSonnet, Effort: model.ClaudeEffortMedium},
		"default":      {Model: model.ClaudeModelFable, Effort: model.ClaudeEffortDefault},
	}}
	if _, err := reviewassets.InstallNativeAgents(home, adapter, opts); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		file, name, frontmatter string
		forbiddenTools          []string
	}{
		{"gentle-ai-explore.md", "gentle-ai-explore", "model: haiku\ntools:", []string{"Edit", "Write", "Bash"}},
		{"gentle-ai-worker.md", "gentle-ai-worker", "model: opus\neffort: high\ntools:", []string{"Agent"}},
		{"gentle-ai-verify.md", "gentle-ai-verify", "model: sonnet\neffort: medium\ntools:", []string{"Edit", "Write", "Agent"}},
	} {
		raw, err := os.ReadFile(filepath.Join(adapter.SubAgentsDir(home), tc.file))
		if err != nil {
			t.Fatalf("%s not installed: %v", tc.file, err)
		}
		content := string(raw)
		end := strings.Index(content, "\n---\n")
		if !strings.HasPrefix(content, "---\nname: "+tc.name+"\n") || end < 0 {
			t.Fatalf("%s frontmatter malformed:\n%s", tc.file, content)
		}
		frontmatter := content[:end]
		if !strings.Contains(frontmatter, tc.frontmatter) {
			t.Fatalf("%s frontmatter = %q, want %q", tc.file, frontmatter, tc.frontmatter)
		}
		tools := frontmatter[strings.Index(frontmatter, "tools:"):]
		for _, tool := range tc.forbiddenTools {
			if strings.Contains(tools, " "+tool+",") || strings.HasSuffix(tools, " "+tool) {
				t.Fatalf("%s grants forbidden tool %s: %s", tc.file, tool, tools)
			}
		}
		if strings.Contains(content, "{{") {
			t.Fatalf("%s has an unresolved placeholder", tc.file)
		}
	}
	verify, _ := os.ReadFile(filepath.Join(adapter.SubAgentsDir(home), "gentle-ai-verify.md"))
	if strings.Count(string(verify), strings.TrimSpace(assets.MustRead("skills/_shared/verify-method.md"))) != 1 {
		t.Fatal("verifier must carry the canonical verification method exactly once")
	}
}

// A worker class without its own row falls back to General delegation.
func TestClaudeODDAgentsFallBackToGeneralDelegation(t *testing.T) {
	adapter, err := agents.NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	opts := reviewassets.InstallOptions{ClaudePhaseAssignments: map[string]model.ClaudePhaseAssignment{
		"default": {Model: model.ClaudeModelOpus, Effort: model.ClaudeEffortDefault},
	}}
	if _, err := reviewassets.InstallNativeAgents(home, adapter, opts); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(adapter.SubAgentsDir(home), "gentle-ai-worker.md"))
	if err != nil || !strings.Contains(string(raw), "\nmodel: opus\ntools:") {
		t.Fatalf("worker did not fall back to General delegation: %v\n%s", err, raw)
	}
}
