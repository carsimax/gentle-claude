package screens

import (
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func TestAgentOptionsShowsClaudeOnly(t *testing.T) {
	options := AgentOptions()

	if len(options) != 1 || options[0] != model.AgentClaudeCode {
		t.Fatalf("AgentOptions() = %v, want only %q", options, model.AgentClaudeCode)
	}
}
