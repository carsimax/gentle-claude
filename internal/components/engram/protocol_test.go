package engram

import (
	"os"
	"strings"
	"testing"
)

// readTestdata loads a fixture file captured from the pre-consolidation
// source assets (see testdata/*.md). Fixtures are byte-exact snapshots so
// tests can assert canonical-renderer output without depending on the old
// per-adapter asset files, which are deleted once every renderer is green
// (task 2.8). Intentional protocol contract changes update the canonical asset
// and these fixtures in the same change (runtime session identity, #1903
// startup project resolution), so byte equality still catches accidental drift.
func readTestdata(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("ReadFile(testdata/%s) error = %v", name, err)
	}
	return string(data)
}

func TestProtocolFullByteEqualsPreConsolidationClaudeAsset(t *testing.T) {
	want := readTestdata(t, "protocol-full.md")
	got := protocolFull()
	if got != want {
		t.Fatalf("protocolFull() not byte-identical to pre-consolidation claude/engram-protocol.md\nwant (%d bytes):\n%s\ngot (%d bytes):\n%s", len(want), want, len(got), got)
	}
}

func TestProtocolSlimMatchesDecision2Block(t *testing.T) {
	want := readTestdata(t, "protocol-slim.md")
	got := protocolSlim()
	if got != want {
		t.Fatalf("protocolSlim() mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
	// Scenario: "Verified adapter gets the slim section" — slim variant MUST
	// contain a pointer to the full protocol location.
	if !strings.Contains(got, "MCP server instructions and the SessionStart hook") {
		t.Fatal("protocolSlim() missing pointer to the full protocol location")
	}
}

// The runtime registers the session identity; the rendered protocol never
// tells the model to register or invent one.
func TestRenderedProtocolNeverRegistersASession(t *testing.T) {
	for name, rendered := range map[string]string{"full": protocolFull(), "slim": protocolSlim()} {
		if strings.Contains(rendered, "mem_session_start") || strings.Contains(rendered, "session_id") {
			t.Errorf("%s protocol must not direct the model to register or pass a session ID", name)
		}
	}
}

func TestExtractProtocolSectionBoundsAllFourMarkerPairs(t *testing.T) {
	content := protocolAssetContent()

	tests := []struct {
		name           string
		mustHavePrefix string
	}{
		{"full", "## Engram Persistent Memory — Protocol"},
		{"slim", "## Engram Persistent Memory"},
		{"passive-capture", "### PASSIVE CAPTURE"},
		{"compact", "You are compacting a coding session"},
	}

	for _, tt := range tests {
		openMarker := "<!-- section:" + tt.name + " -->"
		closeMarker := "<!-- /section:" + tt.name + " -->"
		if !strings.Contains(content, openMarker) {
			t.Fatalf("canonical asset missing open marker %q", openMarker)
		}
		if !strings.Contains(content, closeMarker) {
			t.Fatalf("canonical asset missing close marker %q", closeMarker)
		}

		section := extractProtocolSection(content, tt.name)
		if section == content {
			t.Fatalf("extractProtocolSection(%q) fell back to full content — markers not bounded correctly", tt.name)
		}
		if !strings.HasPrefix(section, tt.mustHavePrefix) {
			t.Fatalf("extractProtocolSection(%q) = %q, want prefix %q", tt.name, section[:min(40, len(section))], tt.mustHavePrefix)
		}
	}
}
