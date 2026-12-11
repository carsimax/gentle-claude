package agentguidance_test

import (
	"github.com/gentleman-programming/gentle-ai/v5/internal/catalog"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

// claudeAgents is the catalog narrowed to Claude Code, the only supported
// runtime. Tests iterate it where they once iterated catalog.AllAgents().
func claudeAgents() []catalog.Agent {
	var selected []catalog.Agent
	for _, agent := range catalog.AllAgents() {
		if agent.ID == model.AgentClaudeCode {
			selected = append(selected, agent)
		}
	}
	return selected
}
