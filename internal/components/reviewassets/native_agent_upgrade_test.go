package reviewassets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// An install written before the gentle-claude rename recorded its bytes in the
// ownership ledger, so a sync must still treat it as managed and upgrade it to
// the current bytes instead of skipping it as user-edited.
func TestNativeAgentWrittenWithGentleAINameUpgradesOnSync(t *testing.T) {
	adapter, err := agents.NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	if _, err := InstallNativeAgents(home, adapter, InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	dir := adapter.SubAgentsDir(home)
	path := filepath.Join(dir, "gentle-ai-explore.md")
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(current), "gentle-claude codegraph init") {
		t.Fatal("fixture precondition: current explore agent should name gentle-claude")
	}
	old := []byte(strings.ReplaceAll(string(current), "gentle-claude codegraph", "gentle-ai codegraph"))
	if err := os.WriteFile(path, old, 0o644); err != nil {
		t.Fatal(err)
	}
	ledgerFile := ledgerPath(dir)
	raw, err := os.ReadFile(ledgerFile)
	if err != nil {
		t.Fatal(err)
	}
	var ledger ownershipLedger
	if err := json.Unmarshal(raw, &ledger); err != nil {
		t.Fatal(err)
	}
	ledger.Files["gentle-ai-explore.md"] = installedHash(old)
	raw, err = json.Marshal(ledger)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ledgerFile, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := InstallNativeAgents(home, adapter, InstallOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Skipped) != 0 {
		t.Fatalf("old managed agent was skipped as user-owned: %v", result.Skipped)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(current) {
		t.Fatalf("agent not upgraded to current bytes: %v", err)
	}
}
