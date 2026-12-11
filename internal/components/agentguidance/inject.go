package agentguidance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/internal/agents"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

// RoutingSectionID is the managed marker section that owns routing guidance.
// It is deliberately independent of the SDD sections so that installing or
// removing optional SDD assets can never add or drop routing guidance.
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

// RoutingOptions supplies a caller-resolved settings path for adapters whose
// guidance is delivered through a managed orchestrator definition. The adapter
// retains its normal targetDir-derived path when SettingsPath is empty.
//
// ReviewContract renders the native review execution contract embedded in the
// orchestrator of a receipt-driven development runtime. It takes precedence
// over the package-level fallback (SetReviewContractSource); installers must
// always set it.
type RoutingOptions struct {
	// TODO(claude-only C3 wave 3): remove SettingsPath after consumers.
	SettingsPath   string
	ReviewContract ReviewContractSource
	// TODO(claude-only C3 wave 3): remove the three Codex assignment fields
	// after consumers; Claude never reads them.
	CodexPhaseModelAssignments  map[string]string
	CodexModelAssignments       map[string]model.CodexEffort
	CodexCarrilModelAssignments map[string]string
	ClaudeModelAssignments      map[string]model.ClaudeModelAlias
	ClaudePhaseAssignments      map[string]model.ClaudePhaseAssignment
	// ClaudeOrchestratorMode selects the Claude Code workflow mode. Empty and
	// organic render the default guidance unchanged; full-delegation appends
	// the override section after the ODD worker assignments.
	ClaudeOrchestratorMode model.ClaudeOrchestratorMode
	// ClaudeGlobalModules opts the user-global Claude install into a core
	// CLAUDE.md plus on-demand modules under its config directory. Only a
	// caller installing the global scope may set it; every other agent and
	// the default keep the monolithic delivery.
	ClaudeGlobalModules bool
	// CodexGlobalModules is ignored: Codex is no longer a supported runtime.
	// TODO(claude-only C3 wave 3): remove after consumers.
	CodexGlobalModules bool
}

// InjectRoutingWithOptions installs the organic routing guidance for one
// supported agent under targetDir, which is the installation root the adapter
// resolves its configuration paths from, using a caller-resolved settings path
// when the adapter's effective configuration authority differs from its
// ordinary targetDir-derived path.
//
// Delivery is strategy-aware: writing one markdown file for every adapter would
// land the guidance in a scope the agent never loads, or inside a template its
// own installer rewrites from an embedded asset on the next sync.
//
// Claude Code also receives its orchestrator instructions as a second
// managed section placed ahead of routing (see RenderOrchestrator); a v3.7.0
// sdd-orchestrator block is converted in place so exactly one remains.
//
// Only the marked sections are owned by Gentle AI: everything a user wrote
// around them is preserved verbatim, and a second identical injection is a no-op.
func InjectRoutingWithOptions(targetDir string, agent model.AgentID, options RoutingOptions) (Result, error) {
	// Render before resolving the delivery so an unsupported agent is rejected
	// without having touched the filesystem.
	rendered, err := RenderRouting(agent)
	if err != nil {
		return Result{}, err
	}
	if agent == model.AgentClaudeCode {
		rendered += "\n\n### Claude ODD worker assignments\n\nUse the selected role’s values as native Agent `model` and `effort` for ODD, not RDD; the installed `gentle-ai-explore`, `gentle-ai-worker`, and `gentle-ai-verify` agents already carry them. Omit `effort` for `default` or when Agent lacks it (requires Claude Code 2.1.292+). General delegation fills only unassigned roles.\n\n" +
			model.RenderClaudeODDAssignments(options.ClaudeModelAssignments, options.ClaudePhaseAssignments)
		if options.ClaudeOrchestratorMode == model.ClaudeOrchestratorFullDelegation {
			rendered += claudeFullDelegationSection
		}
	}

	delivery, err := resolveRoutingDelivery(targetDir, agent, options)
	if err != nil {
		return Result{}, err
	}

	// Keep the boundary in the unconditional guidance carrier, independent of
	// persona and SDD selection. Nesting inside the owned routing section also
	// preserves it when other component writers retain that section.
	rendered = InjectRemoteAuthorization(rendered)

	// The orchestrator travels with routing into the same always-loaded scope
	// and the same write, so the two can never land in different files or be
	// half-applied. With Claude global modules that scope receives the core,
	// which keeps every critical policy, and the modules it points at.
	var orchestrator string
	var modules []orchestratorModule
	if delivery.kind == deliveryOrchestratorModules {
		// Pointers name the absolute directory of the planned module paths.
		bundle, err := buildOrchestratorModules(agent, options.ReviewContract, filepath.Dir(delivery.paths[1]))
		if err != nil {
			return Result{}, err
		}
		orchestrator, modules = bundle.core, bundle.modules
	} else {
		orchestrator, err = RenderOrchestratorWithSource(agent, options.ReviewContract, "")
		if err != nil {
			return Result{}, err
		}
	}
	merge := func(existing string) string {
		existing = injectOrchestratorSection(existing, orchestrator)
		return filemerge.InjectMarkdownSection(existing, RoutingSectionID, rendered)
	}

	if delivery.kind == deliveryOrchestratorModules {
		return commitOrchestratorCoreAt(filepath.Dir(delivery.paths[0]), delivery.paths[0], merge, modules)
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

// routingDeliveryKind names the scopes Claude Code loads guidance from.
type routingDeliveryKind int

const (
	deliveryPromptSection routingDeliveryKind = iota
	// deliveryOrchestratorModules is a user-global core plus modules; its paths
	// are the core, every known module name and the ledger.
	deliveryOrchestratorModules
)

// routingDelivery is the single resolution of how and where guidance reaches
// Claude Code. It is intentionally pure so the path reporter and the injector
// can share it without the reporter gaining write side effects.
type routingDelivery struct {
	kind    routingDeliveryKind
	adapter agents.Adapter
	paths   []string
}

// resolveRoutingDelivery selects the delivery strategy and its target paths.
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

	if options.ClaudeGlobalModules {
		configDir := adapter.GlobalConfigDir(targetDir)
		if !filepath.IsAbs(configDir) {
			return routingDelivery{}, fmt.Errorf("%w: %s global modules need an absolute config dir, got %q", ErrInvalidTarget, agent, configDir)
		}
		corePath := adapter.SystemPromptFile(targetDir)
		if !filepath.IsAbs(corePath) || filepath.Dir(corePath) != configDir {
			return routingDelivery{}, fmt.Errorf("%w: %s global module core %q is outside config dir %q", ErrInvalidTarget, agent, corePath, configDir)
		}
		return routingDelivery{kind: deliveryOrchestratorModules, adapter: adapter, paths: orchestratorCorePathsFor(configDir, filepath.Base(corePath))}, nil
	}

	promptPath := adapter.SystemPromptFile(targetDir)
	if strings.TrimSpace(promptPath) == "" {
		return routingDelivery{}, fmt.Errorf("%w: adapter %q exposes no system prompt file", ErrInvalidTarget, agent)
	}
	return routingDelivery{kind: deliveryPromptSection, adapter: adapter, paths: []string{promptPath}}, nil
}

// DeliversThroughOrchestratorPrompt reports whether an agent reads its
// always-on instructions from an OpenCode-family managed orchestrator agent
// definition. Claude Code never does.
//
// TODO(claude-only C3 wave 3): remove after consumers.
func DeliversThroughOrchestratorPrompt(agent model.AgentID) bool {
	return agent == model.AgentOpenCode || agent == model.AgentKilocode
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

// claudeFullDelegationSection overrides the inline routes of the Claude
// routing block so the orchestrator only coordinates. It is appended only when
// the persisted orchestrator mode is full-delegation.
const claudeFullDelegationSection = "\n\n### Orchestrator workflow mode: full delegation\n\n" +
	"You are a COORDINATOR in full delegation mode: you never implement. This overrides every inline route in these instructions (Direct inline, the Small path, Writer trigger limits, and inline fixes after verification or correction): every authorized mutation of repository content of any kind (source, tests, docs, fixtures, configuration) goes to a bounded `gentle-ai-worker` agent with its code, tests, and docs together, whatever its size. If `gentle-ai-worker` is unavailable, use a general agent with the same bounded instructions and report the fallback. If no writer can run, report that blocker; never edit a file yourself.\n\n" +
	"What stays yours: authorize, explore for routing, decide, ask, track, commit, verify, and report. Reads, `git` state checks, and the spot check are yours. Task Size still decides tracking and risk, never who writes.\n\n" +
	"One writer per unit of behavior, never split across writers, and never launched while a unit it depends on still runs. Independent units with disjoint edit surfaces launch together in the same message; units that need the same file run one at a time. Continue a progressing writer instead of starting a new one per fix. You own git: writers never commit, push, or run repository-wide formatters or installs. Allowed edit surfaces stay mandatory.\n\n" +
	"Switch modes with `gentle-ai sync --orchestrator-mode organic|full-delegation`; the change applies to new sessions."
