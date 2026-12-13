package engram

import (
	"strings"
	"testing"
)

// normalizeForSemanticMatch collapses all whitespace runs (including line
// wraps) into single spaces and lowercases, so semantic invariants are
// asserted on meaning-bearing phrases rather than on exact formatting or
// byte layout (issue #1042 acceptance scope).
func normalizeForSemanticMatch(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

type deliveryGuaranteeInvariant struct {
	name   string
	phrase string
}

// deliveryGuaranteeInvariants are the semantic rules every rendered protocol
// surface must state so that memory bookkeeping can never replace the final
// user-facing reply.
var deliveryGuaranteeInvariants = []deliveryGuaranteeInvariant{
	{"memory-is-bookkeeping", "bookkeeping, never the reply"},
	{"save-before-the-final-answer", "save before the final answer"},
	{"turn-ends-with-the-answer", "end the turn with that answer"},
}

// The failure contract states the negative prohibition; an opposite wording
// ("may block") must not satisfy it.
var failureContract = []deliveryGuaranteeInvariant{
	{"failure-never-blocks", "a failed memory call never blocks it"},
}

func missingDeliveryGuaranteeInvariants(content string) []string {
	normalized := normalizeForSemanticMatch(content)
	invariants := append(append([]deliveryGuaranteeInvariant{}, deliveryGuaranteeInvariants...), failureContract...)
	missing := make([]string, 0)
	for _, inv := range invariants {
		if !strings.Contains(normalized, inv.phrase) {
			missing = append(missing, inv.name)
		}
	}
	return missing
}

// TestDeliveryGuaranteeSemantics_RenderedSurfaces asserts the delivery
// guarantee on every rendered protocol variant, independent of golden
// byte-equality: full (unknown engram version) and slim (version floor met).
func TestDeliveryGuaranteeSemantics_RenderedSurfaces(t *testing.T) {
	surfaces := map[string]string{"full": protocolFull(), "slim": protocolSlim()}

	for surfaceName, content := range surfaces {
		for _, missing := range missingDeliveryGuaranteeInvariants(content) {
			t.Errorf("surface %q violates delivery-guarantee invariant %q", surfaceName, missing)
		}
	}
}

func TestDeliveryGuaranteeSemantics_RejectsOppositeFailureContract(t *testing.T) {
	const positive = "a failed memory call never blocks it"
	const opposite = "a failed memory call may block it"

	for name, content := range map[string]string{"full": protocolFull(), "slim": protocolSlim()} {
		t.Run(name, func(t *testing.T) {
			normalizedContent := normalizeForSemanticMatch(content)
			mutated := strings.Replace(normalizedContent, positive, opposite, 1)
			if mutated == normalizedContent {
				t.Fatalf("positive failure contract was not found in %s surface", name)
			}
			if missing := missingDeliveryGuaranteeInvariants(mutated); len(missing) == 0 {
				t.Fatalf("opposite failure contract was incorrectly accepted")
			}
		})
	}
}
