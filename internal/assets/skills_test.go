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
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("odd-workflow/SKILL.md missing %q", want)
		}
	}

	delegation := MustRead("skills/odd-workflow/references/delegation.md")
	for _, want := range []string{
		"### Delegation Triggers",
		"**Writer trigger:**",
		"### Work Routing Ladder",
		"### Allowed edit surfaces",
		"### Delegated Verification Gate",
		"### Claude ODD worker assignments",
		"`odd-explorer`",
	} {
		if !strings.Contains(delegation, want) {
			t.Errorf("odd-workflow/references/delegation.md missing %q", want)
		}
	}

	reference := MustRead("skills/odd-workflow/references/odd-reference.md")
	for _, want := range []string{"### Organic Driven Development", "Delivery follows work units"} {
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
