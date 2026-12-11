package screens

import (
	"strings"

	"github.com/carsimax/gentle-claude/v5/internal/model"
	"github.com/carsimax/gentle-claude/v5/internal/tui/styles"
)

// ClaudeSettingsWelcomeOption is the welcome menu label that opens the Claude
// Code settings screen.
const ClaudeSettingsWelcomeOption = "Claude Code settings"

// Row indexes of the Claude Code settings screen.
const (
	ClaudeSettingsRowPermission = iota
	ClaudeSettingsRowOrchestrator
	ClaudeSettingsRowApply
	ClaudeSettingsRowBack
)

// ClaudeSettingsRowCount is the number of selectable rows.
const ClaudeSettingsRowCount = 4

// ClaudePermissionModes lists the permission modes in cycling order.
var ClaudePermissionModes = []model.ClaudePermissionMode{
	model.ClaudePermissionYolo,
	model.ClaudePermissionSuperYolo,
	model.ClaudePermissionChuckNorris,
}

// ClaudeOrchestratorModes lists the orchestrator modes in cycling order.
var ClaudeOrchestratorModes = []model.ClaudeOrchestratorMode{
	model.ClaudeOrchestratorOrganic,
	model.ClaudeOrchestratorFullDelegation,
}

// NormalizeClaudePermissionMode maps an empty or unknown value to the default.
func NormalizeClaudePermissionMode(mode model.ClaudePermissionMode) model.ClaudePermissionMode {
	if mode.Valid() {
		return mode
	}
	return model.ClaudePermissionSuperYolo
}

// NormalizeClaudeOrchestratorMode maps an empty or unknown value to organic.
func NormalizeClaudeOrchestratorMode(mode model.ClaudeOrchestratorMode) model.ClaudeOrchestratorMode {
	if mode.Valid() {
		return mode
	}
	return model.ClaudeOrchestratorOrganic
}

// NextClaudePermissionMode returns the mode after the given one, wrapping.
// The empty value means "not managed"; it is part of the cycle only when
// allowUnmanaged is set (the permissions component is not installed).
func NextClaudePermissionMode(mode model.ClaudePermissionMode, allowUnmanaged bool) model.ClaudePermissionMode {
	if mode == "" {
		return model.ClaudePermissionYolo
	}
	mode = NormalizeClaudePermissionMode(mode)
	if mode == model.ClaudePermissionChuckNorris && allowUnmanaged {
		return ""
	}
	for i, candidate := range ClaudePermissionModes {
		if candidate == mode {
			return ClaudePermissionModes[(i+1)%len(ClaudePermissionModes)]
		}
	}
	return model.ClaudePermissionSuperYolo
}

// NextClaudeOrchestratorMode returns the other orchestrator mode.
func NextClaudeOrchestratorMode(mode model.ClaudeOrchestratorMode) model.ClaudeOrchestratorMode {
	if NormalizeClaudeOrchestratorMode(mode) == model.ClaudeOrchestratorFullDelegation {
		return model.ClaudeOrchestratorOrganic
	}
	return model.ClaudeOrchestratorFullDelegation
}

// ClaudePermissionModeDescription returns the one-line description of a mode.
func ClaudePermissionModeDescription(mode model.ClaudePermissionMode) string {
	if mode == "" {
		return "gentle-ai leaves Claude permissions alone; Claude asks for permissions"
	}
	switch NormalizeClaudePermissionMode(mode) {
	case model.ClaudePermissionYolo:
		return "bypass prompts; destructive commands ask, hard reset/force push denied"
	case model.ClaudePermissionChuckNorris:
		return "no prompts and no gentle-ai guards; private files readable"
	default:
		return "no prompts; private paths and catastrophic rm blocked (default)"
	}
}

// ClaudeOrchestratorModeDescription returns the one-line description of a mode.
func ClaudeOrchestratorModeDescription(mode model.ClaudeOrchestratorMode) string {
	if NormalizeClaudeOrchestratorMode(mode) == model.ClaudeOrchestratorFullDelegation {
		return "every change goes to gentle-ai-worker"
	}
	return "the orchestrator may implement inline"
}

// RenderClaudeSettings renders the Claude Code settings screen.
func RenderClaudeSettings(permission model.ClaudePermissionMode, orchestrator model.ClaudeOrchestratorMode, cursor int) string {
	permissionLabel := "not managed (Claude asks for permissions)"
	if permission != "" {
		permission = NormalizeClaudePermissionMode(permission)
		permissionLabel = string(permission)
	}
	orchestrator = NormalizeClaudeOrchestratorMode(orchestrator)

	var b strings.Builder
	b.WriteString(styles.TitleStyle.Render("Claude Code settings"))
	b.WriteString("\n\n")
	b.WriteString(styles.SubtextStyle.Render("Global Claude Code settings applied by a Claude-only sync."))
	b.WriteString("\n\n")

	rows := []string{
		"Permission mode: " + permissionLabel,
		"Orchestrator mode: " + string(orchestrator),
		"Apply",
		"← Back",
	}
	b.WriteString(renderOptions(rows, cursor))
	b.WriteString("\n")
	switch cursor {
	case ClaudeSettingsRowPermission:
		b.WriteString(styles.SubtextStyle.Render(permissionLabel + ": " + ClaudePermissionModeDescription(permission)))
	case ClaudeSettingsRowOrchestrator:
		b.WriteString(styles.SubtextStyle.Render(string(orchestrator) + ": " + ClaudeOrchestratorModeDescription(orchestrator)))
	}
	b.WriteString("\n\n")
	b.WriteString(styles.HelpStyle.Render("j/k: navigate • enter: change/select • esc: back"))
	return b.String()
}
