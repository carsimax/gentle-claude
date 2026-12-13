package assets

import (
	"strings"
	"testing"
)

// The always-loaded prompt is minimal; the ODD workflow and the RDD review
// lifecycle live in on-demand skills. These pin that the key rules moved with
// them.
func TestODDWorkflowSkillCarriesTheProtocol(t *testing.T) {
	skill := MustRead("skills/odd-workflow/SKILL.md")
	for _, want := range []string{
		"### ODD protocol",
		"1. **Authorize.**",
		"7. **Close.**",
		"### Task Size",
		"**Risk line**",
		"references/delegation.md",
		"references/odd-reference.md",
		"Spec: odd/tasks/<feature>.md",
		"reproduce it before deciding it already works",
		"Never invent a pass",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("odd-workflow/SKILL.md missing %q", want)
		}
	}

	delegation := MustRead("skills/odd-workflow/references/delegation.md")
	for _, want := range []string{
		"### When to delegate",
		"one to two minutes",
		"loses detail",
		"### Briefing a writer",
		"## Allowed edit surfaces",
		"does not widen the surface itself",
		"Writers do not commit",
		"disjoint",
		"Existing helpers and invariants",
		"### Verification",
		"hard to detect, hard to undo or reach beyond the change",
		"`gentle-claude review assess",
		"`rdd-review` skill",
		"`odd-explorer`",
	} {
		if !strings.Contains(delegation, want) {
			t.Errorf("odd-workflow/references/delegation.md missing %q", want)
		}
	}

	reference := MustRead("skills/odd-workflow/references/odd-reference.md")
	for _, want := range []string{
		"### The feature document",
		"## Specs",
		"## Log",
		"### Test-first policy",
		"observe RED before implementing",
		"differential check",
		"Delivery follows work units",
	} {
		if !strings.Contains(reference, want) {
			t.Errorf("odd-workflow/references/odd-reference.md missing %q", want)
		}
	}

	for name, content := range map[string]string{"SKILL.md": skill, "delegation.md": delegation, "odd-reference.md": reference} {
		if strings.Contains(content, "{{GENTLE_AI_") || strings.Contains(content, "%d") {
			t.Errorf("odd-workflow %s carries an unresolved template token", name)
		}
	}
}

// Delegation is guidance with its cost, not a mandate: the skill must not
// regrow boosters, mandatory-trigger wording, or numeric evidence budgets.
func TestODDWorkflowSkillStaysGuidanceNotMandate(t *testing.T) {
	total := 0
	for _, path := range []string{
		"skills/odd-workflow/SKILL.md",
		"skills/odd-workflow/references/delegation.md",
		"skills/odd-workflow/references/odd-reference.md",
	} {
		text := MustRead(path)
		total += len(text)
		for _, banned := range []string{
			"MANDATORY", "CRITICAL", "routing defect", "Writer trigger", "Mapping trigger",
			"10k tokens", "150k", "approximately 5", "3 calls", "is mandatory",
		} {
			if strings.Contains(text, banned) {
				t.Errorf("%s carries %q", path, banned)
			}
		}
		if strings.Contains(text, " MUST ") || strings.Contains(text, " NEVER ") {
			t.Errorf("%s carries an upper-case booster", path)
		}
	}
	// Roughly half of the 38.8KB the skill had when the delegation triggers were mandatory.
	if total > 21*1024 {
		t.Errorf("odd-workflow skill text is %d bytes; keep it at about half of the old 38.8KB", total)
	}
}

func TestRDDReviewSkillCarriesTheLifecycleRules(t *testing.T) {
	skill := MustRead("skills/rdd-review/SKILL.md")
	for _, want := range []string{
		"## Entry rule",
		"Before running any review lifecycle command",
		"_shared/review-execution-contract.md",
		"do not start a review and tell the user to run `gentle-claude sync`",
		"gentle-claude review mode enable|disable|status",
		"gentle-claude review assess --cwd <repo> --agent <runtime-agent-id>",
		"--base-ref <last reviewed boundary> --committed-only --json",
		"Native Checking Contract",
		"stop hook",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("rdd-review/SKILL.md missing %q", want)
		}
	}
	if strings.Contains(skill, "gentle-ai review") {
		t.Error("rdd-review/SKILL.md must name the executable gentle-claude")
	}
}
