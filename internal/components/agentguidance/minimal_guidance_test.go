package agentguidance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/managedownership"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// minimalBlockCap bounds the always-loaded working guidance. The block points at
// on-demand skills for everything else, so it has to stay small.
const minimalBlockCap = 3 * 1024

func managedBlock(t *testing.T, content, section string) string {
	t.Helper()
	open := managedOpenMarker(section)
	closing := managedCloseMarker(section)
	start := strings.Index(content, open)
	end := strings.Index(content, closing)
	if start < 0 || end < start {
		t.Fatalf("CLAUDE.md has no well-formed %q block:\n%s", section, content)
	}
	return content[start+len(open) : end]
}

func injectedClaudeMD(t *testing.T, home string) string {
	t.Helper()
	if _, err := InjectRoutingWithOptions(home, model.AgentClaudeCode, RoutingOptions{}); err != nil {
		t.Fatal(err)
	}
	return readFile(t, filepath.Join(home, ".claude", "CLAUDE.md"))
}

func TestInstalledGuidanceIsOneMinimalBlock(t *testing.T) {
	body := injectedClaudeMD(t, t.TempDir())
	block := managedBlock(t, body, OrchestratorSectionID)

	if len(block) > minimalBlockCap {
		t.Errorf("orchestrator block is %d bytes, want at most %d", len(block), minimalBlockCap)
	}
	for _, want := range []string{
		"Ask before destructive or irreversible actions",
		"before publishing",
		"Preserve unrelated changes in the working tree",
		"explicit user authorization for the destination, the operation and the credential or session",
		"Understand the existing code before changing it",
		"focused test and run the relevant tests",
		"check its other callers",
		"only when it saves real context or runs independent work in parallel",
		"`odd-workflow` skill",
		"`rdd-review` skill",
		"`gentle-claude review`",
		"review stop hook",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("minimal block misses %q:\n%s", want, block)
		}
	}

	// One block only: routing and its nested remote boundary are gone, and no
	// retired process text or booster survives anywhere in the file.
	for _, section := range []string{RoutingSectionID, "remote-authorization"} {
		if strings.Contains(body, managedOpenMarker(section)) || strings.Contains(body, managedCloseMarker(section)) {
			t.Errorf("CLAUDE.md still carries the %q block", section)
		}
	}
	for _, unwanted := range []string{
		"ODD protocol", "Delegation Triggers", "Task Size", "Implementation Routing",
		"Delegated Verification Gate", "Native Checking Contract", "COORDINATOR",
		"MANDATORY", "CRITICAL", "MUST", "ODD worker assignments",
	} {
		if strings.Contains(body, unwanted) {
			t.Errorf("CLAUDE.md still contains %q", unwanted)
		}
	}
	if regexp.MustCompile(`\b\d+k\b|approximately \d+|at most \d+ calls`).MatchString(block) {
		t.Errorf("minimal block carries a numeric budget:\n%s", block)
	}
}

const oldInstallPersona = "<!-- gentle-ai:persona -->\nPersona text.\n<!-- /gentle-ai:persona -->\n"
const oldInstallEngram = "<!-- gentle-ai:engram-protocol -->\nEngram protocol text.\n<!-- /gentle-ai:engram-protocol -->\n"
const oldInstallCodegraph = "<!-- gentle-ai:codegraph-guidance -->\nCodeGraph guidance text.\n<!-- /gentle-ai:codegraph-guidance -->\n"

// oldInstall is the shape an install from before the minimal harness left in
// CLAUDE.md: persona, engram, the full orchestrator, the routing block with its
// nested remote boundary, codegraph, and the user's own text around them.
func oldInstall() string {
	return "# My own rules\n\nAlways answer briefly.\n\n" +
		oldInstallPersona + "\n" + oldInstallEngram + "\n" +
		"<!-- gentle-ai:orchestrator -->\n## Agent Teams Orchestrator\n\n### Organic Driven Development Is The Default Workflow (MANDATORY)\n\nODD protocol, Delegation Triggers, Task Size.\n<!-- /gentle-ai:orchestrator -->\n\n" +
		"<!-- gentle-ai:agent-routing -->\n## Implementation Routing\n\n### ODD protocol\n\nDelegation Triggers and Task Size.\n\n" +
		"<!-- gentle-ai:remote-authorization -->\nRemote operation authorization.\n<!-- /gentle-ai:remote-authorization -->\n<!-- /gentle-ai:agent-routing -->\n\n" +
		oldInstallCodegraph + "\nTrailing user note.\n"
}

func TestOldInstallSyncsToPersonaEngramMinimalAndCodegraph(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(oldInstall()), 0o644); err != nil {
		t.Fatal(err)
	}

	first, err := InjectRoutingWithOptions(home, model.AgentClaudeCode, RoutingOptions{})
	if err != nil || !first.Changed {
		t.Fatalf("first sync = %+v, %v; want a change", first, err)
	}
	body := readFile(t, path)

	for _, section := range []string{RoutingSectionID, "remote-authorization"} {
		if strings.Contains(body, managedOpenMarker(section)) || strings.Contains(body, managedCloseMarker(section)) {
			t.Errorf("synced CLAUDE.md keeps the stale %q block", section)
		}
	}
	for _, stale := range []string{"ODD protocol", "Delegation Triggers", "Task Size", "Implementation Routing", "Remote operation authorization.", "Organic Driven Development"} {
		if strings.Contains(body, stale) {
			t.Errorf("synced CLAUDE.md keeps stale text %q", stale)
		}
	}
	block := managedBlock(t, body, OrchestratorSectionID)
	if !strings.Contains(block, "`odd-workflow` skill") || len(block) > minimalBlockCap {
		t.Errorf("orchestrator block is not the minimal one (%d bytes):\n%s", len(block), block)
	}

	// Persona, engram, codegraph and the user's text outside any marker stay,
	// in order, with the minimal block between engram and codegraph.
	var order []int
	for _, want := range []string{"# My own rules\n\nAlways answer briefly.", oldInstallPersona, oldInstallEngram, managedOpenMarker(OrchestratorSectionID), oldInstallCodegraph, "Trailing user note."} {
		idx := strings.Index(body, want)
		if idx < 0 {
			t.Fatalf("synced CLAUDE.md lost %q:\n%s", want, body)
		}
		order = append(order, idx)
	}
	for i := 1; i < len(order); i++ {
		if order[i] <= order[i-1] {
			t.Errorf("sections are out of order in:\n%s", body)
			break
		}
	}

	second, err := InjectRoutingWithOptions(home, model.AgentClaudeCode, RoutingOptions{})
	if err != nil || second.Changed {
		t.Fatalf("second sync = %+v, %v; want idempotent", second, err)
	}
	if again := readFile(t, path); again != body {
		t.Errorf("second sync rewrote CLAUDE.md:\n%s", again)
	}
}

// An install that used the retired module pilot keeps a core pointing at module
// files. A sync replaces the core with the minimal block and retires the modules
// and their ledger, keeping a module the user edited.
func TestSyncRetiresInstalledOrchestratorModules(t *testing.T) {
	home := t.TempDir()
	configDir := filepath.Join(home, ".claude")
	moduleDir := filepath.Join(configDir, "gentle-ai", "orchestrator")
	if err := os.MkdirAll(moduleDir, 0o755); err != nil {
		t.Fatal(err)
	}
	owned := []byte("owned delegation module\n")
	edited := []byte("module the user edited\n")
	if err := os.WriteFile(filepath.Join(moduleDir, "orchestrator-delegation.md"), owned, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, "orchestrator-writer.md"), edited, 0o644); err != nil {
		t.Fatal(err)
	}
	ledger, err := json.Marshal(map[string]any{
		"version": managedownership.Version,
		"files": map[string]string{
			"orchestrator-delegation.md": managedownership.Hash(owned),
			"orchestrator-writer.md":     managedownership.Hash([]byte("original writer module\n")),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ledgerPath := filepath.Join(moduleDir, orchestratorModuleLedgerName)
	if err := os.WriteFile(ledgerPath, ledger, 0o644); err != nil {
		t.Fatal(err)
	}
	core := "<!-- gentle-ai:orchestrator -->\nCore that reads ~/.claude/gentle-ai/orchestrator/orchestrator-delegation.md\n<!-- /gentle-ai:orchestrator -->\n"
	if err := os.WriteFile(filepath.Join(configDir, "CLAUDE.md"), []byte(core), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := InjectRoutingWithOptions(home, model.AgentClaudeCode, RoutingOptions{}); err != nil {
		t.Fatal(err)
	}

	body := readFile(t, filepath.Join(configDir, "CLAUDE.md"))
	if strings.Contains(body, "orchestrator-delegation.md") || !strings.Contains(body, "`odd-workflow` skill") {
		t.Errorf("core was not replaced by the minimal block:\n%s", body)
	}
	assertPathRetired(t, filepath.Join(moduleDir, "orchestrator-delegation.md"))
	assertPathRetired(t, ledgerPath)
	if got := readFile(t, filepath.Join(moduleDir, "orchestrator-writer.md")); got != string(edited) {
		t.Errorf("a module the user edited was changed: %q", got)
	}
}

func assertPathRetired(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("%s still present: %v", path, err)
	}
}
