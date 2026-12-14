package agentguidance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// fullDelegationSectionWant is the exact text full-delegation appends to the
// minimal block. The installed bytes are the contract: change it on purpose.
const fullDelegationSectionWant = "### Delegation mode: full-delegation\n" +
	"- This overrides the delegation line above. You coordinate; you do not edit repository files yourself. Route every repository change to a `gentle-ai-worker` launch that states the goal, what is ruled out, and an `## Allowed edit surfaces` section; launch independent writers together.\n" +
	"- Use `gentle-ai-explore` for broad read-only mapping and `gentle-ai-verify` for checks you want run independently; do small targeted reads and git operations yourself.\n" +
	"- Review each worker report, spot-check one claim, then report to the user.\n" +
	"- When the user asks for one inline edit, do it inline.\n"

// fullDelegationBlockCap bounds the orchestrator block in full-delegation: the
// minimal cap plus room for the one extra section.
const fullDelegationBlockCap = minimalBlockCap + 1024

const delegationHeading = "### Delegation mode: full-delegation"

func claudeMDPath(home string) string { return filepath.Join(home, ".claude", "CLAUDE.md") }

func injectMode(t *testing.T, home string, mode model.ClaudeOrchestratorMode) Result {
	t.Helper()
	result, err := InjectRoutingWithOptions(home, model.AgentClaudeCode, RoutingOptions{ClaudeOrchestratorMode: mode})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestFullDelegationSectionIsVerbatimAndEndsTheMinimalBlock(t *testing.T) {
	home := t.TempDir()
	injectMode(t, home, model.ClaudeOrchestratorFullDelegation)
	body := readFile(t, claudeMDPath(home))
	block := managedBlock(t, body, OrchestratorSectionID)

	if strings.Count(body, delegationHeading) != 1 {
		t.Fatalf("CLAUDE.md carries the section %d times, want 1", strings.Count(body, delegationHeading))
	}
	if !strings.HasSuffix(block, "\n\n"+fullDelegationSectionWant) {
		t.Fatalf("block does not end with the verbatim section after a blank line:\n%s", block)
	}
	if len(fullDelegationSectionWant) >= 900 {
		t.Errorf("section is %d bytes, want under 900", len(fullDelegationSectionWant))
	}
	if len(block) > fullDelegationBlockCap {
		t.Errorf("full-delegation block is %d bytes, want at most %d", len(block), fullDelegationBlockCap)
	}
	for _, unwanted := range []string{"MUST", "CRITICAL", "MANDATORY", "COORDINATOR"} {
		if strings.Contains(fullDelegationSectionWant, unwanted) {
			t.Errorf("section carries booster %q", unwanted)
		}
	}
}

func TestOrganicRenderIgnoresModeUnlessFullDelegation(t *testing.T) {
	render := func(mode model.ClaudeOrchestratorMode) string {
		home := t.TempDir()
		injectMode(t, home, mode)
		return readFile(t, claudeMDPath(home))
	}
	base := render("")
	for _, mode := range []model.ClaudeOrchestratorMode{model.ClaudeOrchestratorOrganic, "bogus"} {
		if got := render(mode); got != base {
			t.Fatalf("mode %q must render byte-identical to the unset render", mode)
		}
	}
	if strings.Contains(base, delegationHeading) || strings.Contains(strings.ToLower(base), "full-delegation") {
		t.Fatal("organic render must not mention full-delegation")
	}
}

func TestSwitchingModeRewritesOnlyTheSectionAndIsIdempotent(t *testing.T) {
	home := t.TempDir()
	path := claudeMDPath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	user := "# My notes\n\nKeep this.\n\n" + oldInstallPersona + "\n" + oldInstallEngram + "\n"
	tail := "\n" + oldInstallCodegraph + "\nTrailing user note.\n"
	if err := os.WriteFile(path, []byte(user+tail), 0o644); err != nil {
		t.Fatal(err)
	}

	injectMode(t, home, model.ClaudeOrchestratorOrganic)
	organic := readFile(t, path)

	if r := injectMode(t, home, model.ClaudeOrchestratorFullDelegation); !r.Changed {
		t.Fatal("switching to full-delegation must change the file")
	}
	full := readFile(t, path)
	if want := strings.Replace(organic, managedCloseMarker(OrchestratorSectionID), "\n"+fullDelegationSectionWant+managedCloseMarker(OrchestratorSectionID), 1); full != want {
		t.Fatalf("full-delegation differs from organic by more than the section:\n%s", full)
	}
	for _, kept := range []string{"# My notes\n\nKeep this.", oldInstallPersona, oldInstallEngram, oldInstallCodegraph, "Trailing user note."} {
		if !strings.Contains(full, kept) {
			t.Errorf("user or foreign content %q lost", kept)
		}
	}

	if r := injectMode(t, home, model.ClaudeOrchestratorFullDelegation); r.Changed {
		t.Fatal("a second full-delegation injection must report no change")
	}
	if r := injectMode(t, home, model.ClaudeOrchestratorOrganic); !r.Changed {
		t.Fatal("switching back must change the file")
	}
	if back := readFile(t, path); back != organic {
		t.Fatalf("organic after full-delegation must restore the organic bytes:\n%s", back)
	}
	if r := injectMode(t, home, model.ClaudeOrchestratorOrganic); r.Changed {
		t.Fatal("a second organic injection must report no change")
	}
}

func TestRenderOrchestratorStaysOrganic(t *testing.T) {
	got, err := RenderOrchestrator(model.AgentClaudeCode)
	if err != nil || strings.Contains(got, delegationHeading) {
		t.Fatalf("RenderOrchestrator must stay the organic block (err=%v)", err)
	}
	full, err := RenderOrchestratorForMode(model.AgentClaudeCode, model.ClaudeOrchestratorFullDelegation)
	if err != nil || full != got+"\n"+fullDelegationSectionWant {
		t.Fatalf("full-delegation render = %q (err=%v)", full, err)
	}
	if _, err := RenderOrchestratorForMode(model.AgentID("pi"), model.ClaudeOrchestratorFullDelegation); err == nil {
		t.Fatal("an unsupported runtime must still be rejected")
	}
}
