package engram

import (
	"strings"
	"testing"
)

// The save cadence in the full protocol must agree with the gentle-engram Pi
// plugin protocol (engram #2348): a request with several fixes is saved once,
// when the request is done, instead of an immediate save after every trigger.
func TestProtocolFullUsesPerRequestSaveCadence(t *testing.T) {
	got := protocolFull()

	for _, want := range []string{
		"Call `mem_save` WITHOUT BEING ASKED after any of these:",
		"A request with several fixes is saved once, when the request is done, unless one fix has a non-obvious root cause worth its own entry. The save may share a turn with other tool calls; it does not need a turn of its own.",
		`If yes, call mem_save before your final answer."`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("protocolFull() missing cadence text %q", want)
		}
	}

	for _, stale := range []string{
		"Call `mem_save` IMMEDIATELY",
		"call mem_save NOW",
	} {
		if strings.Contains(got, stale) {
			t.Errorf("protocolFull() still carries per-trigger immediate-save text %q", stale)
		}
	}
}

// The cadence change must not drop the rules around it.
func TestProtocolFullKeepsRulesAroundSaveCadence(t *testing.T) {
	got := protocolFull()

	for _, want := range []string{
		"### PROACTIVE SAVE TRIGGERS (mandatory — do NOT wait for user to ask)",
		"- Bug fix completed (include root cause)",
		"Self-check after EVERY task",
		"### DELIVERY GUARANTEE — saving is not replying",
		"- **title**:",
		"- **type**:",
		"- **scope**:",
		"- **topic_key**",
		"- **content**",
		"### SESSION CLOSE PROTOCOL",
		"### AFTER COMPACTION",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("protocolFull() lost kept rule %q", want)
		}
	}
}

// mem_session_summary is for significant explicit closure or a handoff, in
// line with the Engram MCP server guidance; ordinary completion never needs it.
func TestProtocolSessionSummaryIsNotRequiredOnEveryDone(t *testing.T) {
	full, slim := protocolFull(), protocolSlim()

	for _, stale := range []string{
		`saying "done"`,
		`Before saying "done"`,
		"This is NOT optional",
		"SESSION CLOSE PROTOCOL (mandatory)",
	} {
		for name, got := range map[string]string{"full": full, "slim": slim} {
			if strings.Contains(got, stale) {
				t.Errorf("%s protocol still carries %q", name, stale)
			}
		}
	}
	for name, got := range map[string]string{"full": full, "slim": slim} {
		if !strings.Contains(got, "significant explicit closure or") {
			t.Errorf("%s protocol missing the significant-closure wording", name)
		}
		if !strings.Contains(strings.ToLower(got), "ordinary") {
			t.Errorf("%s protocol must say ordinary completion needs no summary", name)
		}
	}
	// The after-compaction rule is unchanged.
	if !strings.Contains(full, "IMMEDIATELY call `mem_session_summary` with the compacted summary content") {
		t.Error("full protocol lost the after-compaction rule")
	}
}
