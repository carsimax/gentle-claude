package agentguidance

import (
	"os"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/internal/agents"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

const strictTDDContent = "Strict TDD Mode: enabled"

// StrictTDDPath identifies Claude Code's native system-prompt carrier. Every
// other agent has none.
func StrictTDDPath(targetDir string, agent model.AgentID) string {
	if agent != model.AgentClaudeCode {
		return ""
	}
	adapter, err := agents.NewAdapter(agent)
	if err != nil || !adapter.SupportsSystemPrompt() {
		return ""
	}
	return adapter.SystemPromptFile(targetDir)
}

// InjectStrictTDDWithOptions manages only its owned Markdown section. Agents
// without a carrier are left untouched.
func InjectStrictTDDWithOptions(targetDir string, agent model.AgentID, enabled bool, options RoutingOptions) (Result, error) {
	path := StrictTDDPath(targetDir, agent)
	if path == "" {
		return Result{}, nil
	}
	current, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return Result{}, err
	}
	exists := err == nil
	if !enabled && (!exists || !strings.Contains(string(current), "<!-- gentle-ai:strict-tdd-mode -->")) {
		return Result{}, nil
	}
	content := strictTDDContent
	if !enabled {
		content = ""
	}
	updated := filemerge.InjectMarkdownSection(string(current), "strict-tdd-mode", content)
	if updated == string(current) {
		return Result{}, nil
	}
	written, err := filemerge.WriteFileAtomic(path, []byte(updated), 0o644)
	if err != nil {
		return Result{}, err
	}
	return Result{Changed: written.Changed, Files: []string{path}}, nil
}
