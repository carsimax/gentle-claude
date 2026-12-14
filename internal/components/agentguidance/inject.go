// Package agentguidance owns the always-loaded working guidance projected into
// Claude Code's system prompt: one minimal block of safety and work-approach
// rules that points at the on-demand skills carrying ODD, delegation and the
// review lifecycle. It also retires the blocks earlier installs wrote.
package agentguidance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/components/filemerge"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// RoutingSectionID is the marker section earlier installs used for the routing
// guidance. The minimal harness no longer writes it: every sync removes it, and
// uninstall still recognises it in old installs.
const RoutingSectionID = "agent-routing"

// ErrInvalidTarget rejects an unusable installation root before any write, so
// a caller that lost its resolved home directory fails loudly instead of
// writing guidance into an unexpected location.
var ErrInvalidTarget = errors.New("invalid routing guidance target directory")

// Result mirrors the shape returned by the SDD injector so both installers can
// be aggregated by the same caller.
type Result struct {
	Changed bool
	Files   []string
}

// RoutingOptions tunes where InjectRoutingWithOptions and RoutingPathsWithOptions
// look. The zero value is the ordinary install.
type RoutingOptions struct {
	// ClaudeOrchestratorMode selects the Claude Code workflow mode. Empty and
	// organic render the minimal block unchanged; full-delegation appends the
	// delegation section inside the same managed block.
	ClaudeOrchestratorMode model.ClaudeOrchestratorMode
	// ClaudeGlobalModules makes RoutingPathsWithOptions also report the module
	// files and ledger of the retired user-global module pilot, so a snapshot
	// taken before a sync covers their retirement. It never changes what is
	// written: the modules are retired by every injection that finds a ledger.
	ClaudeGlobalModules bool
}

// InjectRoutingWithOptions installs the always-loaded working guidance for one
// supported agent under targetDir, which is the installation root the adapter
// resolves its configuration paths from.
//
// Claude Code receives one managed orchestrator section (see
// RenderOrchestrator). A v3.7.0 sdd-orchestrator block is converted in place,
// the agent-routing block and the remote-authorization block nested in it are
// removed, and the files of the retired user-global module pilot are retired in
// the same transaction, so exactly one block remains.
//
// Only the marked sections are owned by Gentle AI: everything a user wrote
// around them is preserved verbatim, and a second identical injection is a no-op.
func InjectRoutingWithOptions(targetDir string, agent model.AgentID, options RoutingOptions) (Result, error) {
	// Render before resolving the delivery so an unsupported agent is rejected
	// without having touched the filesystem.
	orchestrator, err := RenderOrchestratorForMode(agent, options.ClaudeOrchestratorMode)
	if err != nil {
		return Result{}, err
	}

	delivery, err := resolveRoutingDelivery(targetDir, agent, options)
	if err != nil {
		return Result{}, err
	}

	merge := func(existing string) string {
		return removeRetiredGuidanceSections(injectOrchestratorSection(existing, orchestrator))
	}

	if delivery.moduleLedger {
		return retireModulesWithCore(delivery.configDir, delivery.paths[0], merge)
	}
	return injectPromptSection(delivery, merge)
}

// RoutingPathsWithOptions reports the exact filesystem paths
// InjectRoutingWithOptions would write for one supported agent under
// targetDir, including any caller-resolved effective settings path, without
// creating or touching anything.
//
// Install and sync must snapshot every file they are about to rewrite. Routing
// guidance is delivered outside the component loop, so a selection whose
// components do not happen to cover the same file would otherwise be rewritten
// without a backup and could never be rolled back. Both answers come from the
// same delivery resolution, so the backup contract cannot drift away from what
// the injector actually writes.
func RoutingPathsWithOptions(targetDir string, agent model.AgentID, options RoutingOptions) ([]string, error) {
	delivery, err := resolveRoutingDelivery(targetDir, agent, options)
	if err != nil {
		return nil, err
	}
	return delivery.paths, nil
}

// routingDelivery is the single resolution of how and where guidance reaches
// Claude Code. It is intentionally pure so the path reporter and the injector
// can share it without the reporter gaining write side effects.
type routingDelivery struct {
	adapter agents.Adapter
	// paths[0] is the system prompt file; the retired module files follow when
	// they are planned.
	paths []string
	// configDir is the absolute runtime config directory, set with moduleLedger.
	configDir string
	// moduleLedger reports that the retired module pilot left its ledger, so the
	// injection retires the modules together with the core.
	moduleLedger bool
}

// resolveRoutingDelivery selects the target paths.
//
// It fails closed on anything that would make the guidance unreachable, because
// an unreachable target is exactly the failure this component exists to
// prevent, and reporting a path the injector cannot write is the same defect
// seen from the backup side.
func resolveRoutingDelivery(targetDir string, agent model.AgentID, options RoutingOptions) (routingDelivery, error) {
	if strings.TrimSpace(targetDir) == "" {
		return routingDelivery{}, fmt.Errorf("%w: %q", ErrInvalidTarget, targetDir)
	}
	if agent != model.AgentClaudeCode {
		return routingDelivery{}, fmt.Errorf("resolve routing guidance adapter for %q: %w", agent, errUnsupportedRuntime)
	}

	adapter, err := agents.NewAdapter(agent)
	if err != nil {
		return routingDelivery{}, fmt.Errorf("resolve routing guidance adapter for %q: %w", agent, err)
	}

	promptPath := adapter.SystemPromptFile(targetDir)
	if strings.TrimSpace(promptPath) == "" {
		return routingDelivery{}, fmt.Errorf("%w: adapter %q exposes no system prompt file", ErrInvalidTarget, agent)
	}
	delivery := routingDelivery{adapter: adapter, paths: []string{promptPath}}

	// The module pilot only ever lived in an absolute user-global config
	// directory with the core beside it; anything else has no ledger to find.
	configDir := adapter.GlobalConfigDir(targetDir)
	if !filepath.IsAbs(configDir) || !filepath.IsAbs(promptPath) || filepath.Dir(promptPath) != configDir {
		if options.ClaudeGlobalModules {
			return routingDelivery{}, fmt.Errorf("%w: %s global modules need an absolute config dir with the core inside it, got %q and %q", ErrInvalidTarget, agent, configDir, promptPath)
		}
		return delivery, nil
	}
	_, _, present, err := globalModuleLedger(targetDir, agent)
	if err != nil {
		return routingDelivery{}, err
	}
	if present || options.ClaudeGlobalModules {
		delivery.paths = orchestratorCorePathsFor(configDir, filepath.Base(promptPath))
	}
	delivery.configDir, delivery.moduleLedger = configDir, present
	return delivery, nil
}

// guidanceMerge folds every managed guidance section into existing content.
type guidanceMerge func(existing string) string

// injectPromptSection is the default delivery: managed marker sections inside
// the adapter's own system prompt file.
func injectPromptSection(delivery routingDelivery, merge guidanceMerge) (Result, error) {
	promptPath := delivery.paths[0]

	existing, err := readFileOrEmpty(promptPath)
	if err != nil {
		return Result{}, err
	}

	updated := merge(existing)

	writeResult, err := filemerge.WriteFileAtomic(promptPath, []byte(updated), filemerge.ExistingFileMode(promptPath, 0o644))
	if err != nil {
		return Result{}, err
	}

	return Result{Changed: writeResult.Changed, Files: []string{promptPath}}, nil
}

// readFileOrEmpty treats a missing prompt file as empty content: the first
// install legitimately has nothing to merge into.
func readFileOrEmpty(path string) (string, error) {
	data, err := readBytesOrEmpty(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func readBytesOrEmpty(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read file %q: %w", path, err)
	}
	return data, nil
}
