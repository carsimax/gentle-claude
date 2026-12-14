package assets

import (
	"strings"
	"testing"
)

// The full-delegation section is installed text loaded on every request in
// that mode: pin the exact bytes so a change is deliberate.
const fullDelegationSection = "### Delegation mode: full-delegation\n" +
	"- This overrides the delegation line above. You coordinate; you do not edit repository files yourself. Route every repository change to a `gentle-ai-worker` launch that states the goal, what is ruled out, and an `## Allowed edit surfaces` section; launch independent writers together.\n" +
	"- Use `gentle-ai-explore` for broad read-only mapping and `gentle-ai-verify` for checks you want run independently; do small targeted reads and git operations yourself.\n" +
	"- Review each worker report, spot-check one claim, then report to the user.\n" +
	"- When the user asks for one inline edit, do it inline.\n"

func TestFullDelegationSectionIsPinned(t *testing.T) {
	got := MustRead("claude/delegation-full-delegation.md")
	if got != fullDelegationSection {
		t.Fatalf("section changed:\n%s", got)
	}
	if len(got) >= 900 {
		t.Errorf("section is %d bytes, want under 900", len(got))
	}
}

func TestFullDelegationSectionNamesTheInstalledAgents(t *testing.T) {
	got := MustRead("claude/delegation-full-delegation.md")
	for _, agent := range []string{"gentle-ai-worker", "gentle-ai-explore", "gentle-ai-verify"} {
		if !strings.Contains(got, "`"+agent+"`") {
			t.Errorf("section does not name %s", agent)
		}
		MustRead("claude/agents/" + agent + ".md")
	}
}
