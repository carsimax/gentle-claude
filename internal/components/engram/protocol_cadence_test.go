package engram

import (
	"strings"
	"testing"
)

// The save cadence must stay per finished request, not an immediate save after
// every trigger (engram #2348), on both rendered surfaces.
func TestProtocolUsesPerRequestSaveCadence(t *testing.T) {
	for name, got := range map[string]string{"full": protocolFull(), "slim": protocolSlim()} {
		if !strings.Contains(got, "one save per finished request is enough") {
			t.Errorf("%s protocol missing per-request save cadence", name)
		}
		for _, stale := range []string{"Call `mem_save` IMMEDIATELY", "call mem_save NOW"} {
			if strings.Contains(got, stale) {
				t.Errorf("%s protocol carries per-trigger immediate-save text %q", name, stale)
			}
		}
	}
}

// mem_session_summary is for significant explicit closure or a handoff and is
// delivered by the Engram MCP server instructions; the always-loaded block must
// never demand it on every "done".
func TestProtocolSessionSummaryIsNotRequiredOnEveryDone(t *testing.T) {
	for name, got := range map[string]string{"full": protocolFull(), "slim": protocolSlim()} {
		for _, stale := range []string{`saying "done"`, `Before saying "done"`, "This is NOT optional", "SESSION CLOSE PROTOCOL (mandatory)"} {
			if strings.Contains(got, stale) {
				t.Errorf("%s protocol still carries %q", name, stale)
			}
		}
	}
	// Only the unknown-version (full) surface repeats the after-compaction rule,
	// because the SessionStart hook is the redundant channel for slim.
	if !strings.Contains(protocolFull(), "After compaction, call `mem_session_summary`, then `mem_context`.") {
		t.Error("full protocol lost the after-compaction rule")
	}
}
