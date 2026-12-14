package agentguidance

import (
	"errors"
	"fmt"
	"strings"

	"github.com/carsimax/gentle-claude/v5/internal/assets"
	"github.com/carsimax/gentle-claude/v5/internal/components/filemerge"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// OrchestratorSectionID is the managed marker section that owns the always-loaded
// working guidance: a short block of safety and work-approach rules plus pointers
// to the on-demand skills that carry ODD, delegation and the review lifecycle.
// It is the only guidance block Gentle Claude writes besides persona, engram and
// codegraph; the old agent-routing block is retired by InjectRoutingWithOptions.
const OrchestratorSectionID = "orchestrator"

// legacyOrchestratorSectionID is the marker v3.7.0 installed the same
// orchestrator under, when the retired SDD component owned it. Upgrades convert
// that block in place so a prompt never carries two orchestrators.
const legacyOrchestratorSectionID = "sdd-orchestrator"

// retiredGuidanceSectionIDs are the blocks earlier installs carried next to the
// orchestrator and that the minimal harness no longer writes. The remote
// authorization boundary was nested inside the routing block; its two-line form
// now lives in the minimal block.
var retiredGuidanceSectionIDs = []string{RoutingSectionID, "remote-authorization"}

const minimalGuidanceAsset = "claude/minimal-guidance.md"

// fullDelegationAsset is the one section full-delegation appends to the
// minimal block, inside the same managed marker pair.
const fullDelegationAsset = "claude/delegation-full-delegation.md"

// ClaudeReviewContractFile is the path, relative to the runtime's skills
// directory, of the installed file that carries the full Claude Code review
// execution contract.
const ClaudeReviewContractFile = "_shared/review-execution-contract.md"

// errUnsupportedRuntime rejects every runtime other than Claude Code.
var errUnsupportedRuntime = errors.New("unsupported runtime: only claude-code is supported")

// RenderOrchestrator returns the minimal always-loaded working guidance of the
// Claude Code runtime. Any other runtime is rejected.
func RenderOrchestrator(agent model.AgentID) (string, error) {
	return RenderOrchestratorForMode(agent, model.ClaudeOrchestratorOrganic)
}

// RenderOrchestratorForMode renders the minimal block for an orchestrator mode.
// Organic, empty and unknown modes render the block alone; full-delegation
// appends one short delegation section after a blank line.
func RenderOrchestratorForMode(agent model.AgentID, mode model.ClaudeOrchestratorMode) (string, error) {
	if agent != model.AgentClaudeCode {
		return "", fmt.Errorf("render orchestrator for %q: %w", agent, errUnsupportedRuntime)
	}
	content, err := assets.Read(minimalGuidanceAsset)
	if err != nil {
		return "", fmt.Errorf("render orchestrator for %q: %w", agent, err)
	}
	rendered := strings.TrimSpace(content) + "\n"
	if mode.Normalized() == model.ClaudeOrchestratorFullDelegation {
		section, err := assets.Read(fullDelegationAsset)
		if err != nil {
			return "", fmt.Errorf("render orchestrator for %q: %w", agent, err)
		}
		rendered += "\n" + strings.TrimSpace(section) + "\n"
	}
	return rendered, nil
}

// removeRetiredGuidanceSections drops the blocks the minimal harness no longer
// writes. Content outside managed markers is never touched, and a file without
// those blocks is returned unchanged.
func removeRetiredGuidanceSections(existing string) string {
	for _, section := range retiredGuidanceSectionIDs {
		existing = filemerge.InjectMarkdownSection(existing, section, "")
	}
	return existing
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
