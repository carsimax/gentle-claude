package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/carsimax/gentle-claude/v5/internal/model"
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

func TestClaudePickerWKeyIsInert(t *testing.T) {
	before := claudePickerModel()
	m := pressW(before)
	if m.Screen != ScreenClaudeModelPicker || m.Cursor != before.Cursor {
		t.Fatalf("screen = %v cursor = %d", m.Screen, m.Cursor)
	}
}

func TestClaudePickerConfigureModelsQueuesOnlyModelAssignments(t *testing.T) {
	m := claudePickerModel()
	m.ModelConfigMode = true
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := updated.(Model)
	if got.PendingSyncOverrides == nil || len(got.PendingSyncOverrides.ClaudePhaseAssignments) == 0 {
		t.Fatalf("overrides = %+v, want queued model assignments", got.PendingSyncOverrides)
	}
}
