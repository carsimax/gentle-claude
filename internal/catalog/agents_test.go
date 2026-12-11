package catalog

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

func TestAllAgentsListsOnlyClaudeCode(t *testing.T) {
	agents := AllAgents()
	if len(agents) != 1 {
		t.Fatalf("AllAgents() = %v, want exactly claude-code", agents)
	}

	agent := agents[0]
	if agent.ID != model.AgentClaudeCode {
		t.Fatalf("AllAgents()[0].ID = %q, want %q", agent.ID, model.AgentClaudeCode)
	}
	if agent.Name != "Claude Code" {
		t.Fatalf("Claude Name = %q, want Claude Code", agent.Name)
	}
	if agent.Tier != model.TierFull {
		t.Fatalf("Claude Tier = %q, want %q", agent.Tier, model.TierFull)
	}
	if agent.ConfigPath != "~/.claude" {
		t.Fatalf("Claude ConfigPath = %q, want ~/.claude", agent.ConfigPath)
	}
	if agent.ReviewNote != "" {
		t.Fatalf("Claude carries an unexpected review note %q", agent.ReviewNote)
	}
}

func TestIsSupportedAgent(t *testing.T) {
	if !IsSupportedAgent(model.AgentClaudeCode) {
		t.Fatalf("IsSupportedAgent(%q) = false, want true", model.AgentClaudeCode)
	}
	for _, retired := range []model.AgentID{
		model.AgentID("opencode"), model.AgentID("codex"), model.AgentID("pi"), model.AgentID("hermes"),
		model.AgentID("conductor"), model.AgentID("github-copilot-cli"), model.AgentID("antigravity"),
	} {
		if IsSupportedAgent(retired) {
			t.Fatalf("IsSupportedAgent(%q) = true, want false for a retired runtime", retired)
		}
	}
}
