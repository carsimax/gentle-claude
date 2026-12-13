package components_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/components/engram"
)

type installedDeliveryGuaranteeInvariant struct {
	name   string
	phrase string
}

// deliveryGuaranteePhrases are the common semantic rules that every installed
// protocol output must state so memory bookkeeping can never replace the final
// user-facing reply (issue #1042 acceptance scope). Matching is done on
// whitespace-normalized, lowercased content so assertions survive reformatting
// and line wraps, unlike golden byte-equality.
var deliveryGuaranteePhrases = []installedDeliveryGuaranteeInvariant{
	{"memory-is-bookkeeping", "bookkeeping, never the reply"},
	{"save-before-the-final-answer", "save before the final answer"},
	{"turn-ends-with-the-answer", "end the turn with that answer"},
}

var installedSlimFailureContract = []installedDeliveryGuaranteeInvariant{
	{"failure-never-blocks", "a failed memory call never blocks it"},
}

const slimPositiveFailureContract = "a failed memory call never blocks it"
const slimOppositeFailureContract = "a failed memory call may block it"

func normalizeInstalledDeliveryGuarantee(content string) string {
	return strings.ToLower(strings.Join(strings.Fields(content), " "))
}

func missingInstalledDeliveryGuarantees(content []byte, failureContract []installedDeliveryGuaranteeInvariant) []string {
	normalized := normalizeInstalledDeliveryGuarantee(string(content))
	invariants := append(append([]installedDeliveryGuaranteeInvariant{}, deliveryGuaranteePhrases...), failureContract...)
	missing := make([]string, 0)
	for _, inv := range invariants {
		if !strings.Contains(normalized, inv.phrase) {
			missing = append(missing, inv.name)
		}
	}
	return missing
}

func assertDeliveryGuarantee(t *testing.T, surface string, content []byte, failureContract []installedDeliveryGuaranteeInvariant) {
	t.Helper()
	for _, missing := range missingInstalledDeliveryGuarantees(content, failureContract) {
		t.Errorf("installed output %q violates delivery-guarantee invariant %q", surface, missing)
	}
}

func assertRejectsOppositeFailureContract(t *testing.T, surface string, content []byte, failureContract []installedDeliveryGuaranteeInvariant, positive, opposite string) {
	t.Helper()
	normalizedContent := normalizeInstalledDeliveryGuarantee(string(content))
	mutated := []byte(strings.Replace(
		normalizedContent,
		normalizeInstalledDeliveryGuarantee(positive),
		normalizeInstalledDeliveryGuarantee(opposite),
		1,
	))
	if string(mutated) == normalizedContent {
		t.Fatalf("positive failure contract was not found in installed output %q", surface)
	}
	if missing := missingInstalledDeliveryGuarantees(mutated, failureContract); len(missing) == 0 {
		t.Fatalf("installed output %q accepted opposite failure wording that retained weak fragments", surface)
	}
}

// TestDeliveryGuarantee_InstalledOutputs runs the real injection into a temp
// home and asserts the delivery-guarantee semantics on representative
// installed outputs, one per protocol variant:
//   - Claude Code CLAUDE.md — slim section (engram version above the
//     Decision 1 floor, the surface where the bug was reproduced)
func TestDeliveryGuarantee_InstalledOutputs(t *testing.T) {
	t.Run("claude-slim", func(t *testing.T) {
		home := t.TempDir()
		engram.SetLookPathForTest(t, "/opt/homebrew/bin/engram", "")

		result, err := engram.InjectWithOptions(home, claudeAdapter(), engram.InjectOptions{Version: "1.18.0"})
		if err != nil {
			t.Fatalf("engram.InjectWithOptions(claude) error = %v", err)
		}
		if !result.Changed {
			t.Fatal("engram.InjectWithOptions(claude) changed = false")
		}

		claudeMD := readTestFile(t, filepath.Join(home, ".claude", "CLAUDE.md"))
		assertDeliveryGuarantee(t, "claude CLAUDE.md (slim)", claudeMD, installedSlimFailureContract)
		assertRejectsOppositeFailureContract(t, "claude CLAUDE.md (slim)", claudeMD, installedSlimFailureContract, slimPositiveFailureContract, slimOppositeFailureContract)
	})
}
