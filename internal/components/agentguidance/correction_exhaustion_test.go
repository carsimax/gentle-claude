package agentguidance_test

import (
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/assets"
)

// The installed worker asset keeps the correction-exhaustion policy. The
// orchestrator side of it moved out of the always-loaded prompt with the rest of
// the delegation rules. These checks prove prompt text, not model compliance.
const (
	workerProgress = "A failing check is an obstacle: keep correcting while each attempt names a cause from the output and makes a change to address it. Never repeat the same change or stop because of an attempt count. RED construction is separate from fix correction: harness or setup errors get one self-fix; if the test still cannot reproduce the failure, return `status: partial` with the reproduction blocker and its evidence."
	workerStop     = "Stop correcting and return `status: partial` only if the same cause fails again after a real fix and no new hypothesis exists, passing would require weakening, skipping or rewriting the check, or the fix needs work outside the allowed surfaces or crosses an explicit limit."
	workerHandoff  = "Return the failing command and its output, the remaining implementation work, the missing proof, and your diagnosed cause with evidence. Name the cause in `summary`. That ends your cycle, not the unit: the parent decides the next step from your evidence. Do not start a fresh correction cycle or treat a new session as a reset."
)

// The worker corrects while making progress, hands back partial with evidence,
// and keeps the RED construction setup limit.
func TestWorkerReturnsExhaustionWithACauseAndSeparatesREDConstruction(t *testing.T) {
	t.Parallel()

	worker, err := assets.Read("claude/agents/gentle-ai-worker.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{workerProgress, workerStop, workerHandoff} {
		if count := strings.Count(worker, want); count != 1 {
			t.Errorf("gentle-ai-worker carries %q %d times, want 1", want, count)
		}
	}
	for _, banned := range []string{"explicit human authorization", "human-controlled", "fix it inline", "one correction attempt per failing check"} {
		if strings.Contains(worker, banned) {
			t.Errorf("gentle-ai-worker still says %q", banned)
		}
	}
}
