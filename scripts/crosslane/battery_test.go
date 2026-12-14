package main

import "testing"

func TestCommittedMediumCandidateFailsWhenBaseWriteFails(t *testing.T) {
	battery := &battery{
		workRoot: t.TempDir(),
		lineages: map[string]lineageScope{},
	}

	repo, baseTree, ok := battery.committedMediumCandidate(
		"test", "invalid-base-write", ".", "base", "candidate",
	)
	if ok || repo != "" || baseTree != "" {
		t.Fatalf("committed candidate after base write failure = repo %q, base %q, ok %t", repo, baseTree, ok)
	}
	if len(battery.checks) != 1 {
		t.Fatalf("failure checks = %#v, want exactly one committed-process failure", battery.checks)
	}
	failure := battery.checks[0]
	if failure.Lane != "test" || failure.Name != "committed process base" || failure.Status != statusFail {
		t.Fatalf("base write failure = %#v, want committed process base FAIL", failure)
	}
}

func TestConsentSchemaAcceptsPublishedGenerations(t *testing.T) {
	for schema, want := range map[string]bool{
		"gentle-ai.review-integration.consent/v3": true,
		"gentle-ai.review-integration.consent/v4": true,
		"gentle-ai.review-integration.consent/v2": false,
		"": false,
	} {
		if got := isConsentSchema(schema); got != want {
			t.Errorf("isConsentSchema(%q) = %t, want %t", schema, got, want)
		}
	}
}
