package agentguidance_test

import (
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/assets"
)

// harness-continuity S10 parity: rendered text names the thresholds and guards
// the runtime actually enforces, without changing any threshold. These are
// shipped-policy checks, not model-compliance proof.

// TestResearchLifecycleBatchesIndependentProductQuestions: S4 lets
// independent decisions batch when the interface supports it.
func TestResearchLifecycleBatchesIndependentProductQuestions(t *testing.T) {
	t.Parallel()

	lifecycle, err := assets.Read("skills/_shared/research-lifecycle.md")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(lifecycle, "one focused product question at a time") {
		t.Error("research lifecycle still serializes independent product questions")
	}
	for _, want := range []string{
		"Ask focused product questions, batching independent ones when the interface supports it, and wait for the answers;",
		"do not choose for the user or repeat settled decisions",
	} {
		if !strings.Contains(lifecycle, want) {
			t.Errorf("research lifecycle is missing %q", want)
		}
	}
}
