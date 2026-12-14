package model

import "testing"

func TestAgentClaudeCode(t *testing.T) {
	if AgentClaudeCode != "claude-code" {
		t.Errorf("AgentClaudeCode = %q, want %q", AgentClaudeCode, "claude-code")
	}
}
