package agentguidance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// Retiring the user-global Claude module pilot (the retired
// --claude-orchestrator-modules install option). A sync retires it through
// InjectRoutingWithOptions; the uninstall service calls RetireClaudeGlobalModules
// when Claude is removed completely.

// ClaudeGlobalModulePaths reports every file RetireClaudeGlobalModules may
// change under homeDir: CLAUDE.md, each known module name and the module
// ledger. It returns nil when no ledger exists, because retirement then
// changes nothing. Callers snapshot these paths before retiring.
func ClaudeGlobalModulePaths(homeDir string) ([]string, error) {
	return globalModulePaths(homeDir, model.AgentClaudeCode)
}

func globalModulePaths(homeDir string, agent model.AgentID) ([]string, error) {
	configDir, corePath, present, err := globalModuleLedger(homeDir, agent)
	if err != nil || !present {
		return nil, err
	}
	return orchestratorCorePathsFor(configDir, filepath.Base(corePath)), nil
}

// RetireClaudeGlobalModules replaces the module core in the user-global
// CLAUDE.md with the minimal block, then removes the modules the ledger still
// owns and the ledger itself.
//
// Without a ledger it changes nothing and claims nothing: the install never
// used modules. An invalid ledger, an unsafe module directory or a non-regular
// known module path fails before any write. Modified, unowned and unknown
// files stay, and so does the directory. Only the managed guidance sections of
// CLAUDE.md change; persona, engram and user text around them are preserved.
//
// It runs the transaction with nothing referenced, so the core is published
// before any module is removed and a failure restores the core before any
// module; the same limits apply (see commitPreparedOrchestratorCoreAt).
func RetireClaudeGlobalModules(homeDir string) (Result, error) {
	configDir, corePath, present, err := globalModuleLedger(homeDir, model.AgentClaudeCode)
	if err != nil || !present {
		return Result{}, err
	}
	minimal, err := RenderOrchestrator(model.AgentClaudeCode)
	if err != nil {
		return Result{}, err
	}
	return retireModulesWithCore(configDir, corePath, func(existing string) string {
		return removeRetiredGuidanceSections(injectOrchestratorSection(existing, minimal))
	})
}

// retireModulesWithCore publishes merge's core and retires the modules the
// ledger owns in one transaction.
func retireModulesWithCore(configDir, corePath string, merge guidanceMerge) (Result, error) {
	return commitPreparedOrchestratorCoreAt(configDir, corePath, merge, func() (*orchestratorModuleInstall, error) {
		return prepareOrchestratorModuleRemoval(configDir)
	})
}

func globalModuleLedger(homeDir string, agent model.AgentID) (configDir, corePath string, present bool, err error) {
	adapter, err := agents.NewAdapter(agent)
	if err != nil {
		return "", "", false, err
	}
	configDir = adapter.GlobalConfigDir(homeDir)
	if !filepath.IsAbs(configDir) {
		return "", "", false, fmt.Errorf("%w: %s global modules need an absolute config dir, got %q", ErrInvalidTarget, agent, configDir)
	}
	corePath = adapter.SystemPromptFile(homeDir)
	if !filepath.IsAbs(corePath) || filepath.Dir(corePath) != configDir {
		return "", "", false, fmt.Errorf("%w: %s global module core %q is outside config dir %q", ErrInvalidTarget, agent, corePath, configDir)
	}
	_, err = os.Lstat(filepath.Join(configDir, "gentle-ai", "orchestrator", orchestratorModuleLedgerName))
	// ENOTDIR: a user file sits where a module directory would be, so no ledger.
	if os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) {
		return configDir, corePath, false, nil
	}
	if err != nil {
		return "", "", false, fmt.Errorf("stat orchestrator module ledger: %w", err)
	}
	return configDir, corePath, true, nil
}
