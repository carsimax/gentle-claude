package model

import "fmt"

type AgentID string

// OpenCodeBackgroundIntent is OpenCode's unresolved auto/on/off preference.
type OpenCodeBackgroundIntent string

const (
	OpenCodeBackgroundAuto OpenCodeBackgroundIntent = "auto"
	OpenCodeBackgroundOn   OpenCodeBackgroundIntent = "on"
	OpenCodeBackgroundOff  OpenCodeBackgroundIntent = "off"
)

func (i OpenCodeBackgroundIntent) Valid() bool {
	return i == OpenCodeBackgroundAuto || i == OpenCodeBackgroundOn || i == OpenCodeBackgroundOff
}

// ParseOpenCodeBackgroundIntent validates the persisted and user-supplied
// control vocabulary without selecting a runtime behavior.
func ParseOpenCodeBackgroundIntent(raw string) (OpenCodeBackgroundIntent, error) {
	intent := OpenCodeBackgroundIntent(raw)
	if intent.Valid() {
		return intent, nil
	}
	return "", fmt.Errorf("invalid OpenCode background-subagent intent %q (valid values: auto, on, off)", raw)
}

// PiBackgroundIntent is Pi's unresolved auto/on/off background-subagent
// preference. It deliberately mirrors OpenCodeBackgroundIntent instead of
// generalizing it: each type's JSON state key is baked into persisted state
// files, so sharing one type would couple two independent persistence
// contracts.
type PiBackgroundIntent string

const (
	PiBackgroundAuto PiBackgroundIntent = "auto"
	PiBackgroundOn   PiBackgroundIntent = "on"
	PiBackgroundOff  PiBackgroundIntent = "off"
)

func (i PiBackgroundIntent) Valid() bool {
	return i == PiBackgroundAuto || i == PiBackgroundOn || i == PiBackgroundOff
}

// ParsePiBackgroundIntent validates the persisted and user-supplied control
// vocabulary without selecting a runtime behavior.
func ParsePiBackgroundIntent(raw string) (PiBackgroundIntent, error) {
	intent := PiBackgroundIntent(raw)
	if intent.Valid() {
		return intent, nil
	}
	return "", fmt.Errorf("invalid Pi background-subagent intent %q (valid values: auto, on, off)", raw)
}

const (
	AgentClaudeCode    AgentID = "claude-code"
	AgentOpenCode      AgentID = "opencode"
	AgentKilocode      AgentID = "kilocode"
	AgentGeminiCLI     AgentID = "gemini-cli"
	AgentCursor        AgentID = "cursor"
	AgentVSCodeCopilot AgentID = "vscode-copilot"
	AgentCodex         AgentID = "codex"
	AgentAntigravity   AgentID = "antigravity"
	AgentWindsurf      AgentID = "windsurf"
	AgentKimi          AgentID = "kimi"
	AgentQwenCode      AgentID = "qwen-code"
	AgentKiroIDE       AgentID = "kiro-ide"
	AgentOpenClaw      AgentID = "openclaw"
	AgentPi            AgentID = "pi"
	AgentTrae          AgentID = "trae-ide"
	AgentHermes        AgentID = "hermes"
	AgentConductor     AgentID = "conductor"
)

const AgentGitHubCopilotCLI AgentID = "github-copilot-cli"

// SupportTier indicates how fully an agent supports the Gentleman AI ecosystem.
// All current agents receive the full SDD orchestrator, skill files, MCP config,
// and system prompt injection. The tier is kept as metadata for display purposes.
type SupportTier string

const (
	// TierFull — the agent receives all ecosystem features: SDD orchestrator,
	// skill files, MCP servers, system prompt, and sub-agent delegation.
	TierFull SupportTier = "full"
)

type ComponentID string

const (
	ComponentEngram      ComponentID = "engram"
	ComponentSDD         ComponentID = "sdd"
	ComponentSkills      ComponentID = "skills"
	ComponentContext7    ComponentID = "context7"
	ComponentPersona     ComponentID = "persona"
	ComponentPermission  ComponentID = "permissions"
	ComponentTheme       ComponentID = "theme"
	ComponentClaudeTheme ComponentID = "claude-theme"
)

type UninstallMode string

const (
	UninstallModePartial      UninstallMode = "partial"
	UninstallModeFull         UninstallMode = "full"
	UninstallModeFullRemove   UninstallMode = "full-remove"
	UninstallModeCleanInstall UninstallMode = "clean-install"
)

type EngramUninstallScope string

const (
	EngramUninstallScopeGlobal  EngramUninstallScope = "global"
	EngramUninstallScopeProject EngramUninstallScope = "project"
)

type SkillID string

const (
	SkillSDDInit             SkillID = "sdd-init"
	SkillSDDApply            SkillID = "sdd-apply"
	SkillSDDVerify           SkillID = "sdd-verify"
	SkillSDDExplore          SkillID = "sdd-explore"
	SkillSDDResearch         SkillID = "sdd-research"
	SkillSDDPropose          SkillID = "sdd-propose"
	SkillSDDSpec             SkillID = "sdd-spec"
	SkillSDDDesign           SkillID = "sdd-design"
	SkillSDDTasks            SkillID = "sdd-tasks"
	SkillSDDArchive          SkillID = "sdd-archive"
	SkillSDDOnboard          SkillID = "sdd-onboard"
	SkillGoTesting           SkillID = "go-testing"
	SkillCreator             SkillID = "skill-creator"
	SkillImprover            SkillID = "skill-improver"
	SkillJudgmentDay         SkillID = "judgment-day"
	SkillBranchPR            SkillID = "branch-pr"
	SkillIssueCreation       SkillID = "issue-creation"
	SkillSkillRegistry       SkillID = "skill-registry"
	SkillChainedPR           SkillID = "chained-pr"
	SkillCognitiveDoc        SkillID = "cognitive-doc-design"
	SkillCommentWriter       SkillID = "comment-writer"
	SkillWorkUnitCommits     SkillID = "work-unit-commits"
	SkillRDDDefectWorkflow   SkillID = "rdd-defect-workflow"
	SkillSystemicIssueTriage SkillID = "systemic-issue-triage"
	SkillGentleAIBench       SkillID = "gentle-ai-bench"
)

type PersonaID string

const (
	PersonaGentleman PersonaID = "gentleman"
	// PersonaGentlemanNeutralArtifacts is a legacy alias accepted for backward
	// compatibility. The CLI and sync normalization treat it as PersonaNeutral,
	// and it is never offered as a selectable choice.
	PersonaGentlemanNeutralArtifacts PersonaID = "gentleman-neutral-artifacts"
	PersonaNeutral                   PersonaID = "neutral"
	PersonaCustom                    PersonaID = "custom"
)

// SystemPromptStrategy defines how an agent's system prompt file is managed.
type SystemPromptStrategy int

const (
	// StrategyMarkdownSections uses <!-- gentle-ai:ID --> markers to inject sections
	// into an existing file without clobbering user content (Claude Code CLAUDE.md).
	StrategyMarkdownSections SystemPromptStrategy = iota
	// StrategyFileReplace replaces the entire system prompt file (OpenCode AGENTS.md).
	StrategyFileReplace
	// StrategyAppendToFile appends content to an existing system prompt file.
	StrategyAppendToFile
	// StrategyInstructionsFile writes a dedicated instructions file (e.g. .instructions.md).
	StrategyInstructionsFile
	// StrategyJinjaModules writes separate module files that are included into a
	// thin Jinja2 template (e.g. Kimi's KIMI.md).
	StrategyJinjaModules
	// StrategySteeringFile writes a Kiro steering file with inclusion: always frontmatter.
	StrategySteeringFile
)

// MCPStrategy defines how MCP server configs are written for an agent.
type MCPStrategy int

const (
	// StrategySeparateMCPFiles writes one JSON file per server in a dedicated directory
	// (e.g., ~/.claude/mcp/context7.json).
	StrategySeparateMCPFiles MCPStrategy = iota
	// StrategyMergeIntoSettings merges mcpServers into a settings.json file
	// (e.g., OpenCode, Gemini CLI).
	StrategyMergeIntoSettings
	// StrategyMCPConfigFile writes to a dedicated mcp.json config file (e.g., Cursor ~/.cursor/mcp.json).
	StrategyMCPConfigFile
	// StrategyTOMLFile writes MCP config to a TOML file (e.g., Codex ~/.codex/config.toml).
	StrategyTOMLFile
	// StrategyMergeIntoYAML merges MCP server blocks into a YAML config file using
	// comment-preserving hand-rolled helpers (e.g., Hermes ~/.hermes/config.yaml).
	StrategyMergeIntoYAML
)

type PresetID string

const (
	PresetFullGentleman PresetID = "full-gentleman"
	PresetEcosystemOnly PresetID = "ecosystem-only"
	PresetMinimal       PresetID = "minimal"
	PresetCustom        PresetID = "custom"
)

type SDDModeID string

const (
	SDDModeSingle SDDModeID = "single"
	SDDModeMulti  SDDModeID = "multi"
)

type OpenCodeCommunityPluginID string

const (
	OpenCodePluginSubAgentStatusline OpenCodeCommunityPluginID = "sub-agent-statusline"
	OpenCodePluginSDDEngramManage    OpenCodeCommunityPluginID = "sdd-engram-plugin"
)

type CommunityToolID string

const (
	CommunityToolCodeGraph CommunityToolID = "codegraph"
)

// ClaudeOrchestratorMode selects the Claude Code orchestrator workflow mode.
// Organic is the default workflow; full delegation adds a guidance section
// that routes every authorized mutation to a bounded writer agent. The empty
// value means "not chosen": installers then keep the persisted mode.
type ClaudeOrchestratorMode string

const (
	ClaudeOrchestratorOrganic        ClaudeOrchestratorMode = "organic"
	ClaudeOrchestratorFullDelegation ClaudeOrchestratorMode = "full-delegation"
)

func (m ClaudeOrchestratorMode) Valid() bool {
	return m == ClaudeOrchestratorOrganic || m == ClaudeOrchestratorFullDelegation
}

// ClaudePermissionMode selects how Claude Code permissions are configured.
// Super-yolo is the default and today's overlay: bypassPermissions plus the
// gentle-ai deny list. Yolo adds a destructive-command guard hook on top, and
// chuck-norris keeps bypassPermissions without any gentle-ai deny entries or
// guard. The empty value means "not chosen": installers then keep the
// persisted mode.
type ClaudePermissionMode string

const (
	ClaudePermissionYolo        ClaudePermissionMode = "yolo"
	ClaudePermissionSuperYolo   ClaudePermissionMode = "super-yolo"
	ClaudePermissionChuckNorris ClaudePermissionMode = "chuck-norris"
)

func (m ClaudePermissionMode) Valid() bool {
	return m == ClaudePermissionYolo || m == ClaudePermissionSuperYolo || m == ClaudePermissionChuckNorris
}

// ParseClaudePermissionMode validates the user-supplied and persisted
// vocabulary without selecting a runtime behavior.
func ParseClaudePermissionMode(raw string) (ClaudePermissionMode, error) {
	mode := ClaudePermissionMode(raw)
	if mode.Valid() {
		return mode, nil
	}
	return "", fmt.Errorf("invalid Claude permission mode %q (valid values: yolo, super-yolo, chuck-norris)", raw)
}

// ParseClaudeOrchestratorMode validates the user-supplied and persisted
// vocabulary without selecting a runtime behavior.
func ParseClaudeOrchestratorMode(raw string) (ClaudeOrchestratorMode, error) {
	mode := ClaudeOrchestratorMode(raw)
	if mode.Valid() {
		return mode, nil
	}
	return "", fmt.Errorf("invalid Claude orchestrator mode %q (valid values: organic, full-delegation)", raw)
}
