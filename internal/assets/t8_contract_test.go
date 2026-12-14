package assets

import (
	"strings"
	"testing"
)

func TestInstalledReviewTextRelaysConsentV4(t *testing.T) {
	text := MustRead("skills/rdd-review/SKILL.md") + MustRead("skills/_shared/review-ledger-contract.md")
	for _, want := range []string{"gentle-ai.review-integration.consent/v4", "granted-session"} {
		if !strings.Contains(text, want) {
			t.Errorf("installed review text lacks %q", want)
		}
	}
}

func TestProviderDefectHandoffIsReachable(t *testing.T) {
	text := MustRead("claude/minimal-guidance.md") + MustRead("skills/rdd-review/SKILL.md") + MustRead("skills/odd-workflow/SKILL.md")
	if !strings.Contains(text, "_shared/provider-defect-report.md") {
		t.Error("no installed always-loaded or skill text points at _shared/provider-defect-report.md")
	}
}

func TestRDDReviewSkillDoesNotQuoteRetiredHookPhrase(t *testing.T) {
	if strings.Contains(MustRead("skills/rdd-review/SKILL.md"), "By the review contract entry rule") {
		t.Error("rdd-review quotes the retired stop-hook phrase")
	}
}

func TestOddWorkflowTriggerIsNarrowedToTrackedWork(t *testing.T) {
	skill := MustRead("skills/odd-workflow/SKILL.md")
	guidance := MustRead("claude/minimal-guidance.md")
	for name, text := range map[string]string{"skill description": skill[:strings.Index(skill, "\n---\n\n")], "minimal-guidance": guidance} {
		if strings.Contains(text, "multi-step") {
			t.Errorf("%s still triggers on %q", name, "multi-step")
		}
		if !strings.Contains(text, "multi-session") && !strings.Contains(text, "tracked") {
			t.Errorf("%s does not name multi-session or tracked work", name)
		}
	}
	if !strings.Contains(guidance, "Risk:") {
		t.Error("minimal-guidance lacks the Risk line rule that must survive without the skill")
	}
}

func TestReviewContractDefaultsToOneReliabilityLens(t *testing.T) {
	contract := MustRead("skills/_shared/review-ledger-contract.md")
	start := strings.Index(contract, "## Lens selection")
	end := strings.Index(contract, "## Atomic lifecycle")
	if start < 0 || end < start {
		t.Fatal("review contract lacks a Lens selection section before Atomic lifecycle")
	}
	section := contract[start:end]
	for _, want := range []string{
		"Default to one lens, `reliability`",
		"Add `risk` as a second lens only when",
		"only when that concern is the change's main consequence",
		"`--lenses-reason`",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("lens selection lacks %q", want)
		}
	}
	for _, banned := range []string{"up to four", "Pick every lens"} {
		if strings.Contains(section, banned) {
			t.Errorf("lens selection still defaults to many lenses (%q)", banned)
		}
	}
	skill := MustRead("skills/rdd-review/SKILL.md")
	if strings.Contains(skill, "The orchestrator and adapters never select lenses") {
		t.Error("rdd-review contradicts the contract: the orchestrator does select lenses")
	}
}

func TestMinimalGuidanceAsksForSmallestSufficientWork(t *testing.T) {
	const line = "- Aim for the smallest sufficient work: read the callers of whatever you change, make the edits, run the tests once, and stop."
	guidance := MustRead("claude/minimal-guidance.md")
	if n := strings.Count(guidance, line); n != 1 {
		t.Fatalf("minimal-guidance has the smallest-sufficient-work line %d times, want 1", n)
	}
	start := strings.Index(guidance, "### Work approach\n")
	if start < 0 {
		t.Fatal("minimal-guidance lacks a Work approach section")
	}
	section := guidance[start:]
	if end := strings.Index(section[len("### Work approach\n"):], "\n### "); end >= 0 {
		section = section[:len("### Work approach\n")+end]
	}
	if !strings.HasPrefix(section, "### Work approach\n"+line+"\n") {
		t.Errorf("the line is not the first bullet of Work approach:\n%s", section)
	}
}
