package reviewassets_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/assets"
	"github.com/carsimax/gentle-claude/v5/internal/components/reviewassets"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// The Claude capture runs its own in-process, tool-free reviewer
// (reviewerprovider.ClaudeAdapter), and the installed review contract tells the
// parent never to launch a lens subagent, so the review-* agent files were
// installed but never launched by the product.
var retiredReviewAgentFiles = []string{
	"review-readability.md", "review-refuter.md", "review-reliability.md",
	"review-resilience.md", "review-risk.md",
}

func TestReviewAgentsAreNotShippedForClaude(t *testing.T) {
	for _, name := range retiredReviewAgentFiles {
		if containsFile(reviewassets.NativeAgentManifest[model.AgentClaudeCode], name) {
			t.Errorf("manifest still installs %s", name)
		}
		if _, err := assets.Read("claude/agents/" + name); err == nil {
			t.Errorf("embedded asset claude/agents/%s still exists", name)
		}
	}
	home, adapter, dir := claudeOwnershipDir(t)
	if _, err := reviewassets.InstallNativeAgents(home, adapter, reviewassets.InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	for _, name := range retiredReviewAgentFiles {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("fresh install wrote %s (err=%v)", name, err)
		}
	}
}

func readLedgerFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, reviewassets.OwnershipLedgerFilename))
	if err != nil {
		t.Fatal(err)
	}
	var ledger struct {
		Files map[string]string `json:"files"`
	}
	if err := json.Unmarshal(data, &ledger); err != nil {
		t.Fatal(err)
	}
	return ledger.Files
}

func TestInstallRetiresOwnedReviewAgentsAndKeepsEditedOnes(t *testing.T) {
	home, adapter, dir := claudeOwnershipDir(t)
	// An earlier install owned all five review agents through the ledger.
	if _, err := reviewassets.InstallNativeAgents(home, adapter, reviewassets.InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	files := readLedgerFiles(t, dir)
	for _, name := range retiredReviewAgentFiles {
		body := "installed " + name + "\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		files[name] = sha(body)
	}
	// The user edited one of them after the install.
	edited := filepath.Join(dir, "review-risk.md")
	if err := os.WriteFile(edited, []byte("user edit\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	// A user agent that merely shares the naming scheme, with no ledger entry.
	unowned := filepath.Join(dir, "review-custom.md")
	if err := os.WriteFile(unowned, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(map[string]any{"version": 1, "files": files})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, reviewassets.OwnershipLedgerFilename), encoded, 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := reviewassets.InstallNativeAgents(home, adapter, reviewassets.InstallOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed {
		t.Fatalf("retirement must report a change: %+v", result)
	}
	for _, name := range retiredReviewAgentFiles {
		path := filepath.Join(dir, name)
		_, statErr := os.Lstat(path)
		if name == "review-risk.md" {
			if statErr != nil {
				t.Fatalf("edited %s was removed: %v", name, statErr)
			}
			if data, _ := os.ReadFile(path); string(data) != "user edit\n" {
				t.Fatalf("edited %s changed: %q", name, data)
			}
			continue
		}
		if !os.IsNotExist(statErr) {
			t.Errorf("owned %s survived retirement (err=%v)", name, statErr)
		}
		if !containsFile(result.Files, path) {
			t.Errorf("result.Files misses removed %s: %v", name, result.Files)
		}
	}
	if data, err := os.ReadFile(unowned); err != nil || string(data) != "mine\n" {
		t.Fatalf("unowned user agent touched: %q, %v", data, err)
	}
	after := readLedgerFiles(t, dir)
	for _, name := range retiredReviewAgentFiles {
		if _, present := after[name]; present {
			t.Errorf("ledger still lists retired %s", name)
		}
	}
	// A second run has nothing left to do.
	again, err := reviewassets.InstallNativeAgents(home, adapter, reviewassets.InstallOptions{})
	if err != nil || again.Changed || len(again.Files) != 0 {
		t.Fatalf("second install = %+v, %v; want no change", again, err)
	}
}

func TestNativeAgentFileNamesSnapshotRetiredReviewAgents(t *testing.T) {
	names := reviewassets.NativeAgentFileNames(model.AgentClaudeCode)
	for _, name := range retiredReviewAgentFiles {
		if !containsFile(names, name) {
			t.Errorf("snapshot names miss retired %s, so a failed retirement could not roll back", name)
		}
	}
}
