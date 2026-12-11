package catalog

import "github.com/gentleman-programming/gentle-ai/v5/internal/model"

type Agent struct {
	ID         model.AgentID
	Name       string
	Tier       model.SupportTier
	ConfigPath string

	// ReviewNote, when non-empty, is surfaced on the install review screen
	// whenever this agent is selected. It exists for detection/catalog-only
	// integrations whose selection deserves an explicit expectation setting;
	// writable agents must leave it empty.
	ReviewNote string
}

var allAgents = []Agent{
	{ID: model.AgentClaudeCode, Name: "Claude Code", Tier: model.TierFull, ConfigPath: "~/.claude"},
}

func AllAgents() []Agent {
	agents := make([]Agent, len(allAgents))
	copy(agents, allAgents)
	return agents
}

func IsSupportedAgent(agent model.AgentID) bool {
	for _, current := range allAgents {
		if current.ID == agent {
			return true
		}
	}

	return false
}
