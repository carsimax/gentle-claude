package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/carsimax/gentle-claude/v5/internal/model"
	"github.com/carsimax/gentle-claude/v5/internal/state"
	"github.com/carsimax/gentle-claude/v5/internal/system"
)

func claudePickerModel() Model {
	m := NewModel(system.DetectionResult{}, "dev")
	m.Screen = ScreenClaudeModelPicker
	m.Selection.Agents = []model.AgentID{model.AgentClaudeCode}
	return m
}

func pressW(m Model) Model {
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	return updated.(Model)
}

func TestClaudePickerNoLongerShowsWorkflowModeOrKey(t *testing.T) {
	view := claudePickerModel().View()
	for _, banned := range []string{"Workflow:", "w: workflow mode"} {
		if strings.Contains(view, banned) {
			t.Fatalf("view still contains %q:\n%s", banned, view)
		}
	}
}

func TestClaudePickerWDoesNotToggleWorkflowMode(t *testing.T) {
	m := pressW(claudePickerModel())
	if m.Selection.ClaudeOrchestratorMode != "" {
		t.Fatalf("mode = %q, want unchanged empty", m.Selection.ClaudeOrchestratorMode)
	}
	if m.Screen != ScreenClaudeModelPicker {
		t.Fatalf("screen = %v", m.Screen)
	}

	saved := NewModel(system.DetectionResult{}, "dev", state.InstallState{ClaudeOrchestratorMode: model.ClaudeOrchestratorFullDelegation})
	saved.Screen = ScreenClaudeModelPicker
	saved = pressW(saved)
	if saved.Selection.ClaudeOrchestratorMode != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("saved mode = %q, want full-delegation", saved.Selection.ClaudeOrchestratorMode)
	}
}

func TestClaudePickerConfigureModelsKeepsSavedOrchestratorMode(t *testing.T) {
	m := NewModel(system.DetectionResult{}, "dev", state.InstallState{ClaudeOrchestratorMode: model.ClaudeOrchestratorFullDelegation})
	m.Screen = ScreenClaudeModelPicker
	m.ModelConfigMode = true
	m.Selection.Agents = []model.AgentID{model.AgentClaudeCode}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // balanced preset
	got := updated.(Model)
	if got.PendingSyncOverrides == nil {
		t.Fatal("no sync overrides queued")
	}
	if got.PendingSyncOverrides.ClaudeOrchestratorMode != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("override mode = %q, want saved full-delegation", got.PendingSyncOverrides.ClaudeOrchestratorMode)
	}
}

func TestClaudePickerConfigureModelsWithoutSavedModeLeavesItUnset(t *testing.T) {
	m := claudePickerModel()
	m.ModelConfigMode = true
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := updated.(Model)
	if got.PendingSyncOverrides == nil || got.PendingSyncOverrides.ClaudeOrchestratorMode != "" {
		t.Fatalf("overrides = %+v, want empty mode", got.PendingSyncOverrides)
	}
}
