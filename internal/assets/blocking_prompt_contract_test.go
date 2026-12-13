package assets

import (
	"strings"
	"testing"
)

type providerDefectFixRoute string

const (
	providerDefectRecommendPublishedFix providerDefectFixRoute = "recommend_published_fix"
	providerDefectAddOccurrenceComment  providerDefectFixRoute = "add_occurrence_comment"
	providerDefectPossibleRegression    providerDefectFixRoute = "possible_regression"
)

// providerDefectEvidenceChannel models the prompt contract only. It deliberately
// has no production caller: this PR defines evidence relevance, not installation
// or updater-channel behavior.
func providerDefectEvidenceChannel(installedBuild string) string {
	if strings.Contains(installedBuild, "-rc.") || strings.Contains(installedBuild, "-main.") {
		return "prerelease"
	}
	return "stable"
}

func providerDefectRouteForPublishedFix(installedBuild, fixChannel string, published, predatesFix, containsFixAndReproduces bool) providerDefectFixRoute {
	if !published || providerDefectEvidenceChannel(installedBuild) != fixChannel {
		return providerDefectAddOccurrenceComment
	}
	if predatesFix {
		return providerDefectRecommendPublishedFix
	}
	if containsFixAndReproduces {
		return providerDefectPossibleRegression
	}
	return providerDefectAddOccurrenceComment
}

// harness-continuity S9: the complete provider-defect report workflow lives once
// in this installed shared reference; every orchestrator keeps only the
// classification stub that loads it.
const providerDefectHandoffCanonicalPath = "skills/_shared/provider-defect-report.md"

func TestProviderDefectPublishedFixEvidenceChannelRouting(t *testing.T) {
	cases := []struct {
		name                     string
		installedBuild           string
		fixChannel               string
		published                bool
		predatesFix              bool
		containsFixAndReproduces bool
		want                     providerDefectFixRoute
	}{
		{name: "stable build receives newer stable fix", installedBuild: "2.4.0", fixChannel: "stable", published: true, predatesFix: true, want: providerDefectRecommendPublishedFix},
		{name: "stable build does not switch to RC-only fix", installedBuild: "2.4.0", fixChannel: "prerelease", published: true, predatesFix: true, want: providerDefectAddOccurrenceComment},
		{name: "prerelease build receives newer prerelease fix", installedBuild: "2.5.0-rc.1", fixChannel: "prerelease", published: true, predatesFix: true, want: providerDefectRecommendPublishedFix},
		{name: "main-only fix remains unpublished", installedBuild: "2.5.0-main.1", fixChannel: "prerelease", published: false, predatesFix: true, want: providerDefectAddOccurrenceComment},
		{name: "matching published fix that still reproduces is a possible regression", installedBuild: "2.5.0-rc.2", fixChannel: "prerelease", published: true, containsFixAndReproduces: true, want: providerDefectPossibleRegression},
	}

	contract := providerDefectHandoffSection(t, providerDefectHandoffCanonicalPath)
	for _, required := range []string{
		"First establish that the equivalent has an identified fix verifiably contained by a published release. Then determine the installed build and derive its evidence channel only from its build string: the contract's recognized prerelease tags are `-rc.` and `-main.`; every other build is stable. That release is a relevant published fix only when it is in the installed build's evidence channel.",
		"A fix published only to the other evidence channel is not a relevant published fix for this occurrence: add exactly one occurrence comment",
		"note where the fix is published",
		"Do not recommend switching channels; channel choice is the user's.",
		"A main-only commit, local/source build, unmerged PR, or unsupported assertion is not published-fix evidence, including for prerelease or main builds.",
		"If the installed build predates that release, recommend installing the published fix and reproducing",
	} {
		if !strings.Contains(contract, required) {
			t.Fatalf("canonical provider-defect handoff missing channel-routing rule %q", required)
		}
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := providerDefectRouteForPublishedFix(tt.installedBuild, tt.fixChannel, tt.published, tt.predatesFix, tt.containsFixAndReproduces); got != tt.want {
				t.Fatalf("route = %q, want %q", got, tt.want)
			}
		})
	}
}

func providerDefectHandoffLine(t *testing.T, contract, prefix string) string {
	t.Helper()
	start := strings.Index(contract, prefix)
	if start < 0 {
		t.Fatalf("provider-defect handoff missing invariant line starting %q", prefix)
	}
	end := strings.Index(contract[start:], "\n")
	if end < 0 {
		return contract[start:]
	}
	return contract[start : start+end]
}

func providerDefectHandoffSection(t *testing.T, path string) string {
	t.Helper()
	const heading = "#### Gentle AI Provider Defect Handoff (MANDATORY)"
	content := MustRead(path)
	if path == providerDefectHandoffCanonicalPath {
		// The shared reference is the whole workflow, its output contract included.
		if !strings.Contains(content, "Never resume against unpublished code: a source checkout, a local build, or an unmerged pull request.") {
			t.Fatalf("%s provider-defect handoff missing terminal release boundary", path)
		}
		return strings.TrimSpace(content)
	}
	start := strings.Index(content, heading)
	if start == -1 {
		t.Fatalf("%s missing %q", path, heading)
	}
	contract := content[start:]
	const endMarker = "Never resume against unpublished code: a source checkout, a local build, or an unmerged pull request."
	end := strings.Index(contract, endMarker)
	if end == -1 {
		t.Fatalf("%s provider-defect handoff missing terminal release boundary", path)
	}
	return strings.TrimSpace(contract[:end+len(endMarker)])
}
