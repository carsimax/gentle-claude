package reviewassets

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/assets"
	"github.com/carsimax/gentle-claude/v5/internal/components/agentguidance"
	"github.com/carsimax/gentle-claude/v5/internal/components/communitytool"
	"github.com/carsimax/gentle-claude/v5/internal/components/filemerge"
	"github.com/carsimax/gentle-claude/v5/internal/components/mutationjournal"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// NativeAgentManifest is an explicit allowlist: never enumerate the embedded agents directory.
var NativeAgentManifest = map[model.AgentID][]string{
	model.AgentClaudeCode: {"gentle-ai-explore.md", "gentle-ai-verify.md", "gentle-ai-worker.md", "jd-fix-agent.md", "jd-judge-a.md", "jd-judge-b.md"},
}

// retiredNativeAgents lists agent files earlier installs wrote that the
// installer no longer ships. The Claude capture runs its own in-process,
// tool-free reviewer and the installed review contract forbids launching a lens
// subagent, so the review-* agents were never launched. An install removes a
// retired file only when the ownership ledger proves its bytes are the ones
// Gentle AI wrote; an edited or unrecorded file is left alone.
var retiredNativeAgents = map[model.AgentID][]string{
	model.AgentClaudeCode: {"review-readability.md", "review-refuter.md", "review-reliability.md", "review-resilience.md", "review-risk.md"},
}

// NativeAgentsSupported reports whether the native agent installer handles a runtime.
func NativeAgentsSupported(agent model.AgentID) bool {
	_, installs := NativeAgentManifest[agent]
	return installs
}

// NativeAgentFileNames lists every agent file the installer may write or
// retire for a runtime, so a caller can snapshot all of them before it runs.
func NativeAgentFileNames(agent model.AgentID) []string {
	return append(append([]string(nil), NativeAgentManifest[agent]...), retiredNativeAgents[agent]...)
}

type InstallOptions struct {
	ClaudeModelAssignments    map[string]model.ClaudeModelAlias
	ClaudePhaseAssignments    map[string]model.ClaudePhaseAssignment
	CodeGraphGuidanceMarkdown string
}
type InstallResult struct {
	Changed bool
	Files   []string
	Skipped []string
}

var engramToolPlaceholder = regexp.MustCompile(`\{\{ENGRAM_TOOL_PREFIX\}\}([A-Za-z0-9_]+)`)

type claudeModelResolver interface {
	ClaudeModelID(model.ClaudeModelAlias) string
}

// InstallNativeAgents installs only retained review and Judgment Day native agents.
// It never removes legacy SDD files or user-owned agents.
// legacyassets.RetireSDDAgents retires SDD agents after this runs.
func InstallNativeAgents(home string, adapter agents.Adapter, opts InstallOptions) (InstallResult, error) {
	if !NativeAgentsSupported(adapter.Agent()) {
		return InstallResult{}, fmt.Errorf("unsupported native agent runtime: %s", adapter.Agent())
	}
	names := NativeAgentManifest[adapter.Agent()]
	dir := adapter.SubAgentsDir(home)
	if dir == "" {
		return InstallResult{}, fmt.Errorf("empty native agents directory")
	}
	// Render all inputs before touching the target so missing embedded assets do not partially install.
	rendered := make(map[string]string, len(names))
	for _, name := range names {
		content, err := renderNativeAgent(adapter, name, opts)
		if err != nil {
			return InstallResult{}, err
		}
		rendered[name] = content
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return InstallResult{}, fmt.Errorf("create native agents directory: %w", err)
	}
	ledgerFile := ledgerPath(dir)
	journal := mutationjournal.New(dir)
	// The ledger is captured first; no agent mutation may precede its snapshot.
	if err := journal.Capture(ledgerFile); err != nil {
		return InstallResult{}, fmt.Errorf("capture ownership ledger: %w", err)
	}
	retired := retiredNativeAgents[adapter.Agent()]
	ledger, ledgerExists, err := readOwnership(ledgerFile, append(append([]string(nil), names...), retired...))
	if err != nil {
		return InstallResult{}, err
	}
	type candidate struct {
		name, path    string
		data          []byte
		exists, owned bool
	}
	candidates := make([]candidate, 0, len(names))
	result := InstallResult{}
	for _, name := range names {
		path := filepath.Join(dir, name)
		if err := journal.Validate(path); err != nil {
			return result, err
		}
		if err := journal.Capture(path); err != nil {
			return result, fmt.Errorf("capture native agent %s: %w", name, err)
		}
		data, exists, err := nativeFile(path)
		if err != nil {
			return result, err
		}
		expected, known := ledger.Files[name]
		owned := exists && known && installedHash(data) == expected
		if exists && !owned {
			result.Skipped = append(result.Skipped, path)
		}
		candidates = append(candidates, candidate{name: name, path: path, data: data, exists: exists, owned: owned})
	}
	rollback := func(err error) (InstallResult, error) {
		return InstallResult{Skipped: result.Skipped}, errors.Join(err, journal.Restore())
	}
	// A legacy installation with every candidate skipped has no owned bytes
	// to record. Do not create a ledger merely because it was absent.
	ledgerChanged := false
	for _, name := range retired {
		path := filepath.Join(dir, name)
		if err := journal.Validate(path); err != nil {
			return rollback(err)
		}
		if err := journal.Capture(path); err != nil {
			return rollback(fmt.Errorf("capture retired native agent %s: %w", name, err))
		}
		data, exists, err := nativeFile(path)
		if err != nil {
			return rollback(err)
		}
		expected, known := ledger.Files[name]
		if exists && known && installedHash(data) == expected {
			if _, err := journal.Remove(path); err != nil {
				return rollback(fmt.Errorf("remove retired native agent %s: %w", name, err))
			}
			result.Changed = true
			result.Files = append(result.Files, path)
		}
		if known {
			delete(ledger.Files, name)
			ledgerChanged = true
		}
	}
	for _, c := range candidates {
		if c.exists && !c.owned {
			continue
		}
		desired := []byte(rendered[c.name])
		if !c.exists || string(c.data) != string(desired) {
			if _, err := journal.WriteWithMode(c.path, desired, 0o644); err != nil {
				return rollback(fmt.Errorf("write native agent %s: %w", c.name, err))
			}
			result.Changed = true
			result.Files = append(result.Files, c.path)
		}
		// Hash the bytes at the installed destination rather than the template.
		actual, err := os.ReadFile(c.path)
		if err != nil {
			return rollback(fmt.Errorf("read installed agent %s: %w", c.name, err))
		}
		if string(actual) != string(desired) {
			return rollback(fmt.Errorf("native agent changed after write: %s", c.path))
		}
		hash := installedHash(actual)
		if ledger.Files[c.name] != hash {
			ledger.Files[c.name] = hash
			ledgerChanged = true
		}
	}
	if ledgerChanged && len(ledger.Files) == 0 && ledgerExists {
		// Every entry belonged to a retired agent: an empty ledger owns nothing.
		if _, err := journal.Remove(ledgerFile); err != nil {
			return rollback(fmt.Errorf("remove ownership ledger: %w", err))
		}
		result.Changed = true
		result.Files = append(result.Files, ledgerFile)
	} else if ledgerChanged {
		encoded, err := json.MarshalIndent(ledger, "", "  ")
		if err != nil {
			return rollback(fmt.Errorf("encode ownership ledger: %w", err))
		}
		encoded = append(encoded, '\n')
		if _, err := journal.WriteWithMode(ledgerFile, encoded, 0o644); err != nil {
			return rollback(fmt.Errorf("write ownership ledger: %w", err))
		}
		result.Changed = true
		result.Files = append(result.Files, ledgerFile)
	}
	return result, nil
}

// renderNativeAgent renders one embedded native agent for adapter exactly as
// the installer writes it.
func renderNativeAgent(adapter agents.Adapter, name string, opts InstallOptions) (string, error) {
	path := adapter.EmbeddedSubAgentsDir() + "/" + name
	source, err := assets.Read(path)
	if err != nil {
		return "", fmt.Errorf("read native agent %s: %w", path, err)
	}
	content := source
	if strings.HasPrefix(name, "jd-judge-") {
		content = replaceJudgmentSection(content, JudgmentDayReviewerContract())
	}
	if name == "gentle-ai-verify.md" {
		method, err := assets.Read("skills/_shared/verify-method.md")
		if err != nil {
			return "", fmt.Errorf("read shared verification method: %w", err)
		}
		content = strings.ReplaceAll(content, "{{GENTLE_AI_VERIFY_METHOD}}", strings.TrimSpace(method))
	}
	phase := strings.TrimSuffix(name, ".md")
	if cmr, ok := adapter.(claudeModelResolver); ok {
		assignment := model.ResolveClaudeAssignment(opts.ClaudeModelAssignments, opts.ClaudePhaseAssignments, claudeAssignmentKey(phase))
		content = strings.ReplaceAll(content, "{{CLAUDE_MODEL}}", cmr.ClaudeModelID(assignment.Model))
		effort := ""
		if assignment.Effort != model.ClaudeEffortDefault && model.ClaudeEffortAllowedForModel(assignment.Model, assignment.Effort) {
			effort = "effort: " + string(assignment.Effort)
		}
		if effort == "" {
			content = strings.ReplaceAll(content, "{{CLAUDE_EFFORT_FRONTMATTER}}\r\n", "")
			content = strings.ReplaceAll(content, "{{CLAUDE_EFFORT_FRONTMATTER}}\n", "")
		}
		content = strings.ReplaceAll(content, "{{CLAUDE_EFFORT_FRONTMATTER}}", effort)
	}
	content = engramToolPlaceholder.ReplaceAllString(content, "mcp__engram__$1, mcp__plugin_engram_engram__$1")
	if filepath.Ext(name) == ".md" {
		content = InjectCodeGraphToolGrant(content, adapter.Agent(), opts.CodeGraphGuidanceMarkdown)
		tools := frontmatterTools(content)
		if guidance := codeGraphGuidanceFor(tools, opts.CodeGraphGuidanceMarkdown); guidance != "" {
			content = filemerge.InjectMarkdownSection(content, "codegraph-guidance", guidance)
		}
		content = filemerge.InjectMarkdownSection(content, "agent-language-contract", languageContractFor(tools))
		content = agentguidance.InjectRemoteAuthorization(content)
	}
	return content, nil
}

func replaceJudgmentSection(content, body string) string {
	const heading = "## Review ledger contract"
	start := strings.Index(content, heading)
	if start < 0 {
		return content
	}
	return strings.TrimRight(content[:start], "\n") + "\n\n" + heading + "\n\n" + body + "\n\n"
}

// claudeODDWorkerClass maps each installed ODD agent to the worker class row
// the Claude model picker persists; a missing row falls back to General
// delegation ("default") like the routing table does.
var claudeODDWorkerClass = map[string]string{
	"gentle-ai-explore": "odd-explorer",
	"gentle-ai-worker":  "odd-worker",
	"gentle-ai-verify":  "odd-verify",
}

// claudeAssignmentKey maps a managed agent file to the key the Claude model
// picker persists. ODD agents use their worker class row (claudeODDWorkerClass).
func claudeAssignmentKey(phase string) string {
	if class, ok := claudeODDWorkerClass[phase]; ok {
		return class
	}
	return phase
}

// agentTools is the parsed `tools:` frontmatter line of a native agent. A
// missing line inherits every tool.
type agentTools struct {
	present bool
	entries []string
}

// frontmatterTools parses the `tools:` frontmatter line, if any.
func frontmatterTools(prompt string) agentTools {
	end := strings.Index(prompt, "\n---\n")
	if end < 0 {
		return agentTools{}
	}
	for _, line := range strings.Split(prompt[:end], "\n") {
		value, found := strings.CutPrefix(line, "tools:")
		if !found {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), "[]")
		var entries []string
		for _, entry := range strings.Split(value, ",") {
			if entry = strings.TrimSpace(entry); entry != "" {
				entries = append(entries, entry)
			}
		}
		return agentTools{present: true, entries: entries}
	}
	return agentTools{}
}

func (t agentTools) toolFree() bool { return t.present && len(t.entries) == 0 }

// canWrite reports whether the agent can modify files. An agent without an
// explicit tools line inherits every tool, so it counts as a writer.
func (t agentTools) canWrite() bool {
	if !t.present {
		return true
	}
	for _, entry := range t.entries {
		if entry == "Write" || entry == "Edit" {
			return true
		}
	}
	return false
}

// codeGraphGuidanceFor selects the CodeGraph block by capability: the full
// block for writers, a query-only block for read-only agents, nothing for
// tool-free agents. An empty guidance means CodeGraph is not selected.
func codeGraphGuidanceFor(tools agentTools, guidance string) string {
	switch {
	case strings.TrimSpace(guidance) == "" || tools.toolFree():
		return ""
	case tools.canWrite():
		return guidance
	default:
		return communitytool.CodeGraphQueryGuidanceMarkdown()
	}
}

const languageContractReverifyLine = "Before any Write/Edit whose content is an artifact, re-verify these artifact language rules."

// languageContractFor omits the pre-write re-verify line for agents that
// cannot write or edit files.
func languageContractFor(tools agentTools) string {
	contract := strings.TrimSpace(assets.MustRead("generic/agent-language-contract.md"))
	if tools.canWrite() {
		return contract
	}
	return strings.TrimSpace(strings.Replace(contract, languageContractReverifyLine, "", 1))
}
