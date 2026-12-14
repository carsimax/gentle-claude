package model

import "fmt"

type AgentID string

const AgentClaudeCode AgentID = "claude-code"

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
	SkillODDWorkflow         SkillID = "odd-workflow"
	SkillRDDReview           SkillID = "rdd-review"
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
)

// MCPStrategy defines how MCP server configs are written for an agent.
type MCPStrategy int

const (
	// StrategySeparateMCPFiles writes one JSON file per server in a dedicated directory
	// (e.g., ~/.claude/mcp/context7.json).
	StrategySeparateMCPFiles MCPStrategy = iota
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

type CommunityToolID string

const (
	CommunityToolCodeGraph CommunityToolID = "codegraph"
)

// ClaudeOrchestratorMode selects the Claude Code orchestrator workflow mode.
// Organic is the default; full-delegation appends one short section to the
// always-loaded guidance that routes every repository change to a bounded
// gentle-ai-worker agent. The empty value means "not chosen": installers then
// keep the persisted mode.
type ClaudeOrchestratorMode string

const (
	ClaudeOrchestratorOrganic        ClaudeOrchestratorMode = "organic"
	ClaudeOrchestratorFullDelegation ClaudeOrchestratorMode = "full-delegation"
)

func (m ClaudeOrchestratorMode) Valid() bool {
	return m == ClaudeOrchestratorOrganic || m == ClaudeOrchestratorFullDelegation
}

// Normalized maps an empty or unknown value to organic.
func (m ClaudeOrchestratorMode) Normalized() ClaudeOrchestratorMode {
	if m.Valid() {
		return m
	}
	return ClaudeOrchestratorOrganic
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
