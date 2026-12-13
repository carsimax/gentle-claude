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
