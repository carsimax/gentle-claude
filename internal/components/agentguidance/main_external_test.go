package agentguidance_test

import (
	"os"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/testenv"
)

// TestMain neutralizes ambient agent runtime-dir overrides (PI_CODING_AGENT_DIR
// and friends): this package's claudeAgents() loops would otherwise let a
// developer shell that exports them redirect these tests into a real config
// directory.
func TestMain(m *testing.M) {
	testenv.Isolate()
	os.Exit(m.Run())
}
