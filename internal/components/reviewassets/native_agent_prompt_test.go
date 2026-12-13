package reviewassets_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/components/communitytool"
	"github.com/carsimax/gentle-claude/v5/internal/components/reviewassets"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func installedClaudeAgents(t *testing.T) map[string]string {
	t.Helper()
	adapter, err := agents.NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	opts := reviewassets.InstallOptions{CodeGraphGuidanceMarkdown: communitytool.CodeGraphGuidanceMarkdown()}
	if _, err := reviewassets.InstallNativeAgents(home, adapter, opts); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, name := range reviewassets.NativeAgentManifest[model.AgentClaudeCode] {
		data, err := os.ReadFile(filepath.Join(adapter.SubAgentsDir(home), name))
		if err != nil {
			t.Fatal(err)
		}
		out[name] = string(data)
	}
	return out
}

func TestReadOnlyAgentsGetQueryOnlyCodeGraphGuidance(t *testing.T) {
	installed := installedClaudeAgents(t)
	for _, name := range []string{"gentle-ai-explore.md", "gentle-ai-verify.md", "jd-judge-a.md", "jd-judge-b.md"} {
		body := installed[name]
		if !strings.Contains(body, "never run `codegraph init`, `codegraph sync` or `codegraph index`") {
			t.Errorf("%s missing the query-only CodeGraph guidance", name)
		}
		for _, banned := range []string{"gentle-claude codegraph init --cwd", "codegraph sync -q", "Do not ask the user before initializing"} {
			if strings.Contains(body, banned) {
				t.Errorf("%s (read-only) still carries %q", name, banned)
			}
		}
	}
}

func TestWriterAgentsKeepFullCodeGraphGuidance(t *testing.T) {
	installed := installedClaudeAgents(t)
	for _, name := range []string{"gentle-ai-worker.md", "jd-fix-agent.md"} {
		if !strings.Contains(installed[name], communitytool.CodeGraphGuidanceMarkdown()) {
			t.Errorf("%s lost the full CodeGraph block", name)
		}
	}
}

func TestToolFreeAgentsGetNoCodeGraphBlock(t *testing.T) {
	installed := installedClaudeAgents(t)
	for name, body := range installed {
		if !strings.HasPrefix(name, "review-") {
			continue
		}
		if strings.Contains(body, "## CodeGraph") || strings.Contains(body, "codegraph") {
			t.Errorf("%s (tools: []) carries CodeGraph guidance", name)
		}
	}
}

func TestLanguageReverifyLineOnlyForWriters(t *testing.T) {
	const line = "Before any Write/Edit whose content is an artifact"
	installed := installedClaudeAgents(t)
	for name, body := range installed {
		if !strings.Contains(body, "## Artifact Language Contract") {
			t.Errorf("%s lost the artifact language contract", name)
		}
		writer := name == "gentle-ai-worker.md" || name == "jd-fix-agent.md"
		if got := strings.Contains(body, line); got != writer {
			t.Errorf("%s re-verify line present=%v, want %v", name, got, writer)
		}
	}
}

func TestWorkerHasNoRunnerArchaeology(t *testing.T) {
	body := installedClaudeAgents(t)["gentle-ai-worker.md"]
	for _, banned := range []string{"tool_stall_timeout_ms", "stall_timeout_ms", "RDD-aware pilot"} {
		if strings.Contains(body, banned) {
			t.Errorf("worker still contains %q", banned)
		}
	}
	if !strings.Contains(body, "## Verification") {
		t.Error("worker lost its Verification section")
	}
}
