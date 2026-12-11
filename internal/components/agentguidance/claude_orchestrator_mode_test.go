package agentguidance

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

const fullDelegationSectionWant = "### Orchestrator workflow mode: full delegation\n\n" +
	"You are a COORDINATOR in full delegation mode: you never implement. This overrides every inline route in these instructions (Direct inline, the Small path, Writer trigger limits, and inline fixes after verification or correction): every authorized mutation of repository content of any kind (source, tests, docs, fixtures, configuration) goes to a bounded `gentle-ai-worker` agent with its code, tests, and docs together, whatever its size. If `gentle-ai-worker` is unavailable, use a general agent with the same bounded instructions and report the fallback. If no writer can run, report that blocker; never edit a file yourself.\n\n" +
	"What stays yours: authorize, explore for routing, decide, ask, track, commit, verify, and report. Reads, `git` state checks, and the spot check are yours. Task Size still decides tracking and risk, never who writes.\n\n" +
	"One writer per unit of behavior, never split across writers, and never launched while a unit it depends on still runs. Independent units with disjoint edit surfaces launch together in the same message; units that need the same file run one at a time. Continue a progressing writer instead of starting a new one per fix. You own git: writers never commit, push, or run repository-wide formatters or installs. Allowed edit surfaces stay mandatory.\n\n" +
	"Switch modes with `gentle-ai sync --orchestrator-mode organic|full-delegation`; the change applies to new sessions."

func claudeRoutingFor(t *testing.T, mode model.ClaudeOrchestratorMode) string {
	t.Helper()
	home := t.TempDir()
	if _, err := InjectRoutingWithOptions(home, model.AgentClaudeCode, RoutingOptions{ClaudeOrchestratorMode: mode}); err != nil {
		t.Fatal(err)
	}
	return readFile(t, filepath.Join(home, ".claude", "CLAUDE.md"))
}

func TestClaudeFullDelegationSectionIsVerbatimAndFollowsAssignments(t *testing.T) {
	body := claudeRoutingFor(t, model.ClaudeOrchestratorFullDelegation)
	if !strings.Contains(body, fullDelegationSectionWant) {
		t.Fatal("full delegation section is not verbatim")
	}
	if strings.Index(body, "### Claude ODD worker assignments") > strings.Index(body, "### Orchestrator workflow mode: full delegation") {
		t.Fatal("section must follow the ODD worker assignments")
	}
}

func TestClaudeOrganicRoutingIgnoresModeUnlessFullDelegation(t *testing.T) {
	base := claudeRoutingFor(t, "")
	if got := claudeRoutingFor(t, model.ClaudeOrchestratorOrganic); got != base {
		t.Fatal("organic render must be byte-identical to the unset render")
	}
	if strings.Contains(base, "full delegation") {
		t.Fatal("default routing must not mention full delegation")
	}
}
