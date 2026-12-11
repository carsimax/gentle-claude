package agentguidance

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/gentleman-programming/gentle-ai/v5/internal/agents/capabilitymanifest"
	"github.com/gentleman-programming/gentle-ai/v5/internal/assets"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

// OrchestratorSectionID is the managed marker section that owns the
// orchestrator instructions (coordinator role, lossless blocking prompts,
// delegation and verification gates, and the native review lifecycle).
//
// The ODD protocol itself is owned by the routing section: every orchestrator
// asset points at `## Implementation Routing` instead of restating it, so the
// two sections together carry the protocol exactly once.
const OrchestratorSectionID = "orchestrator"

// legacyOrchestratorSectionID is the marker v3.7.0 installed the same
// orchestrator under, when the retired SDD component owned it. Upgrades convert
// that block in place so a prompt never carries two orchestrators.
const legacyOrchestratorSectionID = "sdd-orchestrator"

const (
	sharedOrchestratorSectionsAsset = "skills/_shared/odd-orchestrator-sections.md"
	runtimeAgentIDPlaceholder       = "{{GENTLE_AI_RUNTIME_AGENT_ID}}"
	reviewExecutionHeading          = "#### Review Execution Contract"
	reviewExecutionNextHeading      = "Cost and Context Balance"
	claudeOrchestratorAsset         = "claude/orchestrator.md"
)

// errUnsupportedRuntime rejects every runtime other than Claude Code.
var errUnsupportedRuntime = errors.New("unsupported runtime: only claude-code is supported")

// ErrMissingReviewContract fails closed when a runtime that advertises the
// native review transport would receive an orchestrator without its review
// execution contract: installing a review lifecycle with no procedure in it is
// worse than refusing the install.
var ErrMissingReviewContract = errors.New("review execution contract source is not configured")

// ReviewContractSource renders the runtime-bound native review execution
// contract. It is reviewassets.ReviewExecutionContractFor in production; the
// seam exists only because reviewassets already imports this package. Callers
// pass it through RoutingOptions.ReviewContract or RenderOrchestratorWithSource.
type ReviewContractSource func(model.AgentID) (string, error)

var (
	reviewContractMu     sync.RWMutex
	reviewContractSource ReviewContractSource
)

// reviewExecutionContract returns the contract for a runtime that receives
// receipt-driven development, or ok=false for one that does not. A non-nil
// source wins over the package-level fallback.
func reviewExecutionContract(agent model.AgentID, source ReviewContractSource) (contract string, ok bool, err error) {
	if _, err := capabilitymanifest.ForAgent(agent); err != nil {
		return "", false, err
	}
	if source == nil {
		reviewContractMu.RLock()
		source = reviewContractSource
		reviewContractMu.RUnlock()
	}
	if source == nil {
		return "", false, fmt.Errorf("review contract source was not wired for %q (set RoutingOptions.ReviewContract): %w", agent, ErrMissingReviewContract)
	}
	contract, err = source(agent)
	if err != nil {
		return "", false, err
	}
	if strings.TrimSpace(contract) == "" {
		return "", false, ErrMissingReviewContract
	}
	return contract, true, nil
}

// sharedOrchestratorSectionPlaceholder matches one {{GENTLE_AI_ODD_SECTION:<name>}}.
var sharedOrchestratorSectionPlaceholder = regexp.MustCompile(`\{\{GENTLE_AI_ODD_SECTION:([^}]*)\}\}`)

// RenderOrchestratorWithSource is RenderOrchestrator with an explicit review
// contract source, which takes precedence over the package-level fallback.
// capability is ignored: Claude Code has no generic small-model variant.
// TODO(claude-only C3 wave 3): drop the parameter after consumers.
func RenderOrchestratorWithSource(agent model.AgentID, source ReviewContractSource, capability string) (string, error) {
	return renderOrchestrator(agent, source, false)
}

// renderOrchestrator is the single render path. annotate keeps the shared
// module fragment markers for the internal core/module construction; the
// public render always strips those exact marker lines.
func renderOrchestrator(agent model.AgentID, source ReviewContractSource, annotate bool) (string, error) {
	if agent != model.AgentClaudeCode {
		return "", fmt.Errorf("render orchestrator for %q: %w", agent, errUnsupportedRuntime)
	}

	path := claudeOrchestratorAsset
	content, err := assets.Read(path)
	if err != nil {
		return "", fmt.Errorf("render orchestrator for %q: %w", agent, err)
	}

	content, err = expandSharedOrchestratorSections(content, annotate)
	if err != nil {
		return "", fmt.Errorf("render orchestrator for %q: %w", agent, err)
	}

	contract, _, err := reviewExecutionContract(agent, source)
	if err != nil {
		return "", fmt.Errorf("render orchestrator for %q: %w", agent, err)
	}
	contract, err = claudeReviewContractPointer(contract)
	if err != nil {
		return "", fmt.Errorf("render orchestrator for %q: %w", agent, err)
	}
	content = replaceSectionBody(content, reviewExecutionHeading, reviewExecutionNextHeading, contract)

	content = strings.ReplaceAll(content, runtimeAgentIDPlaceholder, string(agent))
	if strings.Contains(content, "{{GENTLE_AI_") {
		return "", fmt.Errorf("render orchestrator for %q: unresolved template placeholder in %s", agent, path)
	}
	if !annotate && strings.Contains(content, orchestratorFragmentMarkerToken) {
		return "", fmt.Errorf("render orchestrator for %q: malformed module fragment marker survived the render", agent)
	}
	return strings.TrimSpace(content) + "\n", nil
}

const (
	reviewContractTitle     = "# Native Compact Review Orchestration"
	reviewContractEntryRule = "## Entry rule"
	// ClaudeReviewContractFile is the path, relative to the runtime's skills
	// directory, of the installed file that carries the full Claude Code review
	// execution contract.
	ClaudeReviewContractFile = "_shared/review-execution-contract.md"
)

// claudeReviewContractPointer replaces the full review execution contract in
// the Claude Code orchestrator with its title, its entry rule, and an
// instruction to read the installed file that carries the whole contract. The
// entry rule is cut from the contract itself, so the pointer cannot drift from
// the file it points at.
func claudeReviewContractPointer(contract string) (string, error) {
	start := strings.Index(contract, "\n"+reviewContractEntryRule+"\n")
	if start < 0 {
		return "", fmt.Errorf("review contract has no %q section", reviewContractEntryRule)
	}
	body := contract[start+len(reviewContractEntryRule)+2:]
	if end := strings.Index(body, "\n## "); end >= 0 {
		body = body[:end]
	}
	entry := strings.TrimSpace(body)
	if entry == "" {
		return "", fmt.Errorf("review contract %q section is empty", reviewContractEntryRule)
	}
	instruction := "Before running any review lifecycle command (status, start, capture, acknowledge, recover, abandon), read `" + ClaudeReviewContractFile +
		"` from the runtime's installed skills directory and follow it. If that file is not installed, do not start a review and tell the user to run `gentle-ai sync`."
	return reviewContractTitle + "\n\n" + reviewContractEntryRule + "\n\n" + entry + "\n\n" + instruction, nil
}

// expandSharedOrchestratorSections resolves every shared-section placeholder in
// one pass. A canonical body is literal text, so a placeholder inside one is not
// a nested reference. An unknown section fails rather than shipping a prompt
// with a literal template token in it.
// annotate keeps the module fragment markers inside the canonical bodies.
func expandSharedOrchestratorSections(content string, annotate bool) (string, error) {
	shared, err := assets.Read(sharedOrchestratorSectionsAsset)
	if err != nil {
		return "", err
	}
	var missing []string
	expanded := sharedOrchestratorSectionPlaceholder.ReplaceAllStringFunc(content, func(match string) string {
		name := sharedOrchestratorSectionPlaceholder.FindStringSubmatch(match)[1]
		section := sharedOrchestratorSection
		if annotate {
			section = annotatedSharedOrchestratorSection
		}
		body := section(shared, name)
		if body == "" {
			missing = append(missing, name)
			return match
		}
		return body
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("shared orchestrator sections %q have no canonical body", missing)
	}
	return expanded, nil
}

// sharedOrchestratorSection returns a canonical body without its module
// fragment marker lines, byte for byte the body before the markers existed.
func sharedOrchestratorSection(shared, name string) string {
	return strings.TrimSpace(stripOrchestratorFragmentMarkers(rawSharedOrchestratorSection(shared, name)))
}

func annotatedSharedOrchestratorSection(shared, name string) string {
	return strings.TrimSpace(rawSharedOrchestratorSection(shared, name))
}

func rawSharedOrchestratorSection(shared, name string) string {
	open := "<!-- odd-orchestrator-section:" + name + ":start -->"
	closing := "<!-- odd-orchestrator-section:" + name + ":end -->"
	start := strings.Index(shared, open)
	end := strings.Index(shared, closing)
	if start < 0 || end < start {
		return ""
	}
	return shared[start+len(open) : end]
}

// sectionBounds returns the byte range of the section that opens at heading and
// ends before the next heading named nextHeading, at any level.
func sectionBounds(content, heading, nextHeading string) (int, int, bool) {
	start := strings.Index(content, heading)
	if start < 0 {
		return 0, 0, false
	}
	end := len(content)
	remainder := content[start+len(heading):]
	for _, candidate := range []string{"\n#### " + nextHeading, "\n### " + nextHeading, "\n## " + nextHeading} {
		if relative := strings.Index(remainder, candidate); relative >= 0 {
			end = start + len(heading) + relative + 1
			break
		}
	}
	return start, end, true
}

func replaceSectionBody(content, heading, nextHeading, body string) string {
	start, end, ok := sectionBounds(content, heading, nextHeading)
	if !ok {
		return content
	}
	replacement := heading + "\n\n" + strings.TrimSpace(body) + "\n\n"
	return strings.TrimRight(content[:start], "\n") + "\n\n" + replacement + strings.TrimLeft(content[end:], "\n")
}

// injectOrchestratorSection merges the orchestrator block into existing
// guidance, keeping the v3.7.0 layout: the orchestrator sits ahead of the
// routing block it points to, and a legacy SDD-owned block is converted where
// it stands. Content outside managed markers is never touched.
func injectOrchestratorSection(existing, orchestrator string) string {
	existing = migrateLegacyOrchestratorSection(existing)

	open := managedOpenMarker(OrchestratorSectionID)
	if strings.Contains(existing, open) {
		return filemerge.InjectMarkdownSection(existing, OrchestratorSectionID, orchestrator)
	}

	routing := lineStartIndex(existing, managedOpenMarker(RoutingSectionID))
	if routing < 0 {
		return filemerge.InjectMarkdownSection(existing, OrchestratorSectionID, orchestrator)
	}
	block := open + "\n" + strings.TrimRight(orchestrator, "\n") + "\n" + managedCloseMarker(OrchestratorSectionID) + "\n\n"
	return existing[:routing] + block + existing[routing:]
}

// migrateLegacyOrchestratorSection renames the first well-formed v3.7.0
// sdd-orchestrator block to the current marker so the fresh orchestrator is
// injected in its place, then drops every remaining legacy copy.
func migrateLegacyOrchestratorSection(existing string) string {
	legacyOpen := managedOpenMarker(legacyOrchestratorSectionID)
	legacyClose := managedCloseMarker(legacyOrchestratorSectionID)
	if !strings.Contains(existing, legacyOpen) && !strings.Contains(existing, legacyClose) {
		return existing
	}

	if !strings.Contains(existing, managedOpenMarker(OrchestratorSectionID)) {
		openIdx := strings.Index(existing, legacyOpen)
		closeIdx := strings.Index(existing, legacyClose)
		if openIdx >= 0 && closeIdx > openIdx {
			existing = existing[:openIdx] + managedOpenMarker(OrchestratorSectionID) +
				existing[openIdx+len(legacyOpen):closeIdx] + managedCloseMarker(OrchestratorSectionID) +
				existing[closeIdx+len(legacyClose):]
		}
	}
	return filemerge.InjectMarkdownSection(existing, legacyOrchestratorSectionID, "")
}

func managedOpenMarker(sectionID string) string  { return "<!-- gentle-ai:" + sectionID + " -->" }
func managedCloseMarker(sectionID string) string { return "<!-- /gentle-ai:" + sectionID + " -->" }

// lineStartIndex returns the first index of needle that starts a line.
func lineStartIndex(content, needle string) int {
	offset := 0
	for {
		idx := strings.Index(content[offset:], needle)
		if idx < 0 {
			return -1
		}
		abs := offset + idx
		if abs == 0 || content[abs-1] == '\n' {
			return abs
		}
		offset = abs + 1
	}
}
