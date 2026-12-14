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
		"Resumable from the diff",
		"**Risk line**",
		"### The feature document",
		"## Specs",
		"## Log",
		"Quote the user's exact strings",
		"Spec: odd/tasks/<feature>.md",
		"reproduce it before deciding it already works",
		"observe RED, then GREEN",
		"Never invent a pass",
		"### When to delegate",
		"one to two minutes",
		"## Allowed edit surfaces",
		"does not widen the surface itself",
		"Writers do not commit",
		"`gentle-claude review assess",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("odd-workflow/SKILL.md missing %q", want)
		}
	}
	if strings.Contains(skill, "{{GENTLE_AI_") || strings.Contains(skill, "%d") {
		t.Error("odd-workflow SKILL.md carries an unresolved template token")
	}
	for _, gone := range []string{"references/delegation.md", "references/odd-reference.md"} {
		if _, err := Read("skills/odd-workflow/" + gone); err == nil {
			t.Errorf("odd-workflow still ships %s; the skill is a single file", gone)
		}
	}
}

// Delegation is guidance with its cost, not a mandate: the skill must not
// regrow boosters, mandatory-trigger wording, or numeric evidence budgets, and
// it stays a single essentials file.
func TestODDWorkflowSkillStaysGuidanceNotMandate(t *testing.T) {
	entries, err := FS.ReadDir("skills/odd-workflow")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "SKILL.md" {
		t.Errorf("odd-workflow must hold only SKILL.md, got %d entries", len(entries))
	}
	text := MustRead("skills/odd-workflow/SKILL.md")
	for _, banned := range []string{
		"MANDATORY", "CRITICAL", "routing defect", "Writer trigger", "Mapping trigger",
		"10k tokens", "150k", "approximately 5", "3 calls", "is mandatory",
	} {
		if strings.Contains(text, banned) {
			t.Errorf("odd-workflow/SKILL.md carries %q", banned)
		}
	}
	if strings.Contains(text, " MUST ") || strings.Contains(text, " NEVER ") {
		t.Error("odd-workflow/SKILL.md carries an upper-case booster")
	}
	// The skill had 38.8KB when the delegation triggers were mandatory and 20KB after T5.
	if len(text) > 6*1024 {
		t.Errorf("odd-workflow skill text is %d bytes; keep it to the essentials (6KB)", len(text))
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
