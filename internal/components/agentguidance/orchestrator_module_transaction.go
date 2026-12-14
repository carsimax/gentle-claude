package agentguidance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/carsimax/gentle-claude/v5/internal/components/mutationjournal"
)

// The private transaction that retires the module pilot behind the minimal
// core: it publishes the core before removing the modules, so a core that still
// reads a module is never left without it.
//
// The core and the modules keep separate journals, both rooted at the runtime
// config directory, because a rollback must restore the core before touching
// any module: a core that cannot be restored may still reference the new
// modules, and one shared Restore would keep going and remove them.

// commitPreparedOrchestratorCoreAt is the transaction itself. prepare plans the
// module side once the core is captured: the removal that retires the pilot.
// merge receives the captured core bytes, never a second read, so the core
// write compare-and-swaps against exactly what was merged.
func commitPreparedOrchestratorCoreAt(configDir, corePath string, merge guidanceMerge, prepare func() (*orchestratorModuleInstall, error)) (Result, error) {
	if !filepath.IsAbs(configDir) {
		return Result{}, fmt.Errorf("orchestrator core config directory %q is not absolute", configDir)
	}
	if !filepath.IsAbs(corePath) || filepath.Dir(filepath.Clean(corePath)) != filepath.Clean(configDir) {
		return Result{}, fmt.Errorf("orchestrator core path %q is outside config directory %q", corePath, configDir)
	}
	core := mutationjournal.New(configDir)
	if err := core.Capture(corePath); err != nil {
		return Result{}, fmt.Errorf("capture orchestrator core: %w", err)
	}
	before := core.OwnedFile(corePath, "", false, false).Before
	existing := ""
	if before != nil {
		existing = *before
	}
	merged := merge(existing)

	install, err := prepare()
	if err != nil {
		return Result{}, err
	}
	files := []string{corePath}
	for _, write := range slices.Concat(install.writes, install.adopted) {
		files = append(files, write.path)
	}
	files = append(append(files, install.retire...), install.ledgerPath)

	rollback := func(cause error) (Result, error) {
		if err := core.Restore(); err != nil {
			return Result{Changed: true, Files: files}, errors.Join(cause,
				fmt.Errorf("restore orchestrator core; modules not rolled back: %w", err))
		}
		if err := install.restore(); err != nil {
			return Result{Changed: true, Files: files}, errors.Join(cause, fmt.Errorf("restore orchestrator modules: %w", err))
		}
		return Result{Files: files}, cause
	}

	if err := install.stage(); err != nil {
		return rollback(err)
	}
	if _, err := core.WriteWithMode(corePath, []byte(merged), 0o644); err != nil {
		return rollback(fmt.Errorf("publish orchestrator core: %w", err))
	}
	if err := install.finalize(); err != nil {
		return rollback(err)
	}
	if install.removal {
		removeEmptyModuleDirs(install.dir)
	}
	changed := before == nil || *before != merged || len(install.writes) > 0 || len(install.retire) > 0 || install.writeLedger
	return Result{Changed: changed, Files: files}, nil
}

// removeEmptyModuleDirs removes the pilot's module directory and then its
// gentle-ai parent, each only when empty (os.Remove refuses a non-empty
// directory, so a user file keeps its directory). It is best effort after a
// published retirement: a leftover empty directory is harmless.
func removeEmptyModuleDirs(moduleDir string) {
	for _, dir := range []string{moduleDir, filepath.Dir(moduleDir)} {
		if os.Remove(dir) != nil {
			return
		}
	}
}

// orchestratorCorePathsFor lists, without touching the disk, every file
// commitOrchestratorCoreAt may change under configDir: coreFile, each known
// module name, used or not, and the ledger. Backups must be planned from this
// list before the commit, never from its Result.
func orchestratorCorePathsFor(configDir, coreFile string) []string {
	dir := filepath.Join(configDir, "gentle-ai", "orchestrator")
	paths := []string{filepath.Join(configDir, coreFile)}
	for _, name := range orchestratorModuleNames {
		paths = append(paths, filepath.Join(dir, orchestratorModuleFile(name)))
	}
	return append(paths, filepath.Join(dir, orchestratorModuleLedgerName))
}
