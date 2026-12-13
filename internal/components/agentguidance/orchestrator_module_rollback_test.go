package agentguidance

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The retirement plan removes owned modules and the ledger; these tests prove
// the rollback paths undo those removals, so a restore that does nothing fails.

func TestOrchestratorModuleInstallRestoreUndoesStageAndFinalize(t *testing.T) {
	home, configDir, moduleDir, modules := installClaudeModulePilot(t)
	before := snapshotTree(t, home)

	install, err := prepareOrchestratorModuleRemoval(configDir)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	if err := install.stage(); err != nil {
		t.Fatalf("stage: %v", err)
	}
	if err := install.finalize(); err != nil {
		t.Fatalf("finalize: %v", err)
	}
	for _, path := range append(modules, filepath.Join(moduleDir, orchestratorModuleLedgerName)) {
		assertPathRetired(t, path)
	}

	if err := install.restore(); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if after := snapshotTree(t, home); !reflect.DeepEqual(after, before) {
		t.Fatalf("restore did not reinstate the removed modules and ledger:\nbefore %v\nafter  %v", before, after)
	}
}

func TestOrchestratorCoreTransactionRestoresCoreThenModules(t *testing.T) {
	_, configDir, moduleDir, modules := installClaudeModulePilot(t)
	corePath := filepath.Join(configDir, "CLAUDE.md")
	merged := "merged core\n"

	// writer is the last module retired: edit it after the preflight so its
	// removal conflicts once the core is published and delegation is gone.
	edited := modules[1]
	result, err := commitPreparedOrchestratorCoreAt(configDir, corePath, func(string) string { return merged }, func() (*orchestratorModuleInstall, error) {
		install, err := prepareOrchestratorModuleRemoval(configDir)
		if err != nil {
			return nil, err
		}
		writeTestFile(t, edited, "edited after preflight\n", 0o644)
		return install, nil
	})
	if err == nil || result.Changed || !strings.Contains(err.Error(), "retire orchestrator module") {
		t.Fatalf("commit = %+v, %v; want an unchanged result with the retire failure", result, err)
	}

	assertFile(t, corePath, pilotUserCore, 0o600)
	assertFile(t, modules[0], "module delegation\n", 0o644)
	assertFile(t, edited, "edited after preflight\n", 0o644)
	if _, err := os.Lstat(filepath.Join(moduleDir, orchestratorModuleLedgerName)); err != nil {
		t.Fatalf("ledger was not kept: %v", err)
	}
}
