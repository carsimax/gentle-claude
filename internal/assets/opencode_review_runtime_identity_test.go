package assets_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/components/agentguidance"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/reviewassets"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

// openCodeRuntimeCommand matches every review verb that negotiates the runtime
// identity: assess and STATUS carry it onto the next transition, and START
// binds consent to it. Without --agent the consent envelope defaults to
// claude-code (a documented contract), so an OpenCode asset that omits it hands
// an OpenCode session a Claude Code review (#4805, #4808). The tail is the rest
// of the inline command, up to its closing backtick or the end of the line.
var openCodeRuntimeCommand = regexp.MustCompile("gentle-ai review (assess|status|start)\\b([^`\\n]*)")

// TestShippedOpenCodeAssetsDeclareTheOpenCodeRuntime is the ratchet over every
// rendered Claude Code guidance: the runtime declares itself.
func TestShippedOpenCodeAssetsDeclareTheOpenCodeRuntime(t *testing.T) {
	for _, tt := range []struct {
		name  string
		agent model.AgentID
	}{
		{name: "claude-code", agent: model.AgentClaudeCode},
	} {
		t.Run(tt.name, func(t *testing.T) {
			texts := renderedRuntimeGuidance(t, tt.agent)
			commands := 0
			for name, text := range texts {
				for _, match := range openCodeRuntimeCommand.FindAllStringSubmatch(text, -1) {
					commands++
					if !strings.Contains(match[2], "--agent "+string(tt.agent)+" ") {
						t.Errorf("%s: %q does not declare --agent %s", name, match[0], tt.agent)
					}
				}
			}
			if commands == 0 {
				t.Fatalf("no shipped %s text invokes a runtime-negotiating review command; this ratchet would pass vacuously", tt.agent)
			}
		})
	}
}

// renderedRuntimeGuidance renders the orchestrator and routing block agent
// receives, with the runtime identity bound exactly as the renderers bind it.
func renderedRuntimeGuidance(t *testing.T, agent model.AgentID) map[string]string {
	t.Helper()
	orchestrator, err := agentguidance.RenderOrchestratorWithSource(agent, reviewassets.ReviewExecutionContractFor, "")
	if err != nil {
		t.Fatal(err)
	}
	routing, err := agentguidance.RenderRouting(agent)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"rendered orchestrator": orchestrator, "rendered routing block": routing}
}
