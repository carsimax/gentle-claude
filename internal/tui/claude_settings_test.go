package tui

import (
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/carsimax/gentle-claude/v5/internal/model"
	"github.com/carsimax/gentle-claude/v5/internal/state"
	"github.com/carsimax/gentle-claude/v5/internal/system"
	"github.com/carsimax/gentle-claude/v5/internal/tui/screens"
)

func claudeSettingsFromWelcome(t *testing.T, st state.InstallState) Model {
	t.Helper()
	m := NewModel(system.DetectionResult{}, "dev", st)
	m.Screen = ScreenWelcome
	m.Cursor = 5
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := updated.(Model)
	if got.Screen != ScreenClaudeSettings {
		t.Fatalf("screen = %v, want ScreenClaudeSettings", got.Screen)
	}
	got.Cursor = 0
	return got
}

func enterAt(m Model, cursor int) Model {
	m.Cursor = cursor
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	return updated.(Model)
}

func TestWelcomeClaudeSettingsEntryIndex(t *testing.T) {
	opts := screens.WelcomeOptions(nil, true, true)
	if opts[4] != "Configure models" || opts[5] != "Claude Code settings" {
		t.Fatalf("options = %v", opts)
	}
}

func TestWelcomeExistingEntriesStillRoute(t *testing.T) {
	opts := screens.WelcomeOptions(nil, true, true)
	want := map[string]Screen{
		"Manage Custom Agents":       ScreenCustomAgents,
		"Sync configs":               ScreenSync,
		"Configure models":           ScreenModelConfig,
		"Manage backups":             ScreenBackups,
		"Managed uninstall":          ScreenUninstallMode,
		"Community Tools":            ScreenCommunityTools,
		"Start installation":         ScreenDetection,
		"Receipt-Driven Development": ScreenReviewMode,
	}
	for idx, label := range opts {
		screen, ok := want[label]
		if !ok {
			continue
		}
		m := NewModel(system.DetectionResult{}, "dev")
		m.Screen = ScreenWelcome
		m.Cursor = idx
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if got := updated.(Model).Screen; got != screen {
			t.Errorf("%q (index %d): screen = %v, want %v", label, idx, got, screen)
		}
	}
	m := NewModel(system.DetectionResult{}, "dev")
	m.Cursor = len(opts) - 1 // Quit
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Error("Quit did not return a command")
	}
}

var withPermissions = []model.ComponentID{model.ComponentPermission}

func TestClaudeSettingsSeedsNotManagedWithoutPermissionsComponent(t *testing.T) {
	m := claudeSettingsFromWelcome(t, state.InstallState{})
	view := m.View()
	for _, want := range []string{"Permission mode: not managed (Claude asks for permissions)"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
}

func TestClaudeSettingsUnmanagedCyclesThroughAllModesAndBack(t *testing.T) {
	m := claudeSettingsFromWelcome(t, state.InstallState{})
	want := []model.ClaudePermissionMode{model.ClaudePermissionYolo, model.ClaudePermissionSuperYolo, model.ClaudePermissionChuckNorris, ""}
	for i, mode := range want {
		m = enterAt(m, screens.ClaudeSettingsRowPermission)
		if m.ClaudeSettingsPermission != mode {
			t.Fatalf("step %d: mode = %q, want %q", i, m.ClaudeSettingsPermission, mode)
		}
	}
	m = enterAt(m, screens.ClaudeSettingsRowApply)
	if m.PendingSyncOverrides.ClaudePermissionMode != "" {
		t.Fatalf("back on not managed sent %q", m.PendingSyncOverrides.ClaudePermissionMode)
	}
}

func TestClaudeSettingsSeedsDefaults(t *testing.T) {
	m := claudeSettingsFromWelcome(t, state.InstallState{Components: withPermissions})
	view := m.View()
	for _, want := range []string{"Permission mode: super-yolo", "no prompts; private paths and catastrophic rm blocked (default)", "Apply"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
}

func TestClaudeSettingsSeedsFromState(t *testing.T) {
	m := claudeSettingsFromWelcome(t, state.InstallState{ClaudePermissionMode: model.ClaudePermissionChuckNorris})
	view := m.View()
	for _, want := range []string{"Permission mode: chuck-norris", "no prompts and no gentle-ai guards; private files readable"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
}

func TestClaudeSettingsCyclesPermissionMode(t *testing.T) {
	m := claudeSettingsFromWelcome(t, state.InstallState{Components: withPermissions})
	want := []model.ClaudePermissionMode{model.ClaudePermissionChuckNorris, model.ClaudePermissionYolo, model.ClaudePermissionSuperYolo}
	for i, mode := range want {
		m = enterAt(m, screens.ClaudeSettingsRowPermission)
		if m.ClaudeSettingsPermission != mode {
			t.Fatalf("step %d: mode = %q, want %q", i, m.ClaudeSettingsPermission, mode)
		}
	}
	m = enterAt(m, screens.ClaudeSettingsRowPermission) // -> chuck-norris
	m = enterAt(m, screens.ClaudeSettingsRowPermission) // -> yolo
	if !strings.Contains(m.View(), "bypass prompts; destructive commands ask, hard reset/force push denied") {
		t.Fatalf("yolo description missing:\n%s", m.View())
	}
}

func TestClaudeSettingsApplyQueuesClaudeOnlySync(t *testing.T) {
	m := claudeSettingsFromWelcome(t, state.InstallState{Components: withPermissions})
	m = enterAt(m, screens.ClaudeSettingsRowPermission) // chuck-norris
	m = enterAt(m, screens.ClaudeSettingsRowApply)
	if m.Screen != ScreenSync {
		t.Fatalf("screen = %v, want ScreenSync", m.Screen)
	}
	want := &model.SyncOverrides{
		TargetAgents:         []model.AgentID{model.AgentClaudeCode},
		ClaudePermissionMode: model.ClaudePermissionChuckNorris,
	}
	if !reflect.DeepEqual(m.PendingSyncOverrides, want) {
		t.Fatalf("overrides = %+v, want %+v", m.PendingSyncOverrides, want)
	}
}

func TestClaudeSettingsEscReturnsWithoutChange(t *testing.T) {
	m := claudeSettingsFromWelcome(t, state.InstallState{Components: withPermissions})
	m = enterAt(m, screens.ClaudeSettingsRowPermission)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	got := updated.(Model)
	if got.Screen != ScreenWelcome {
		t.Fatalf("screen = %v, want ScreenWelcome", got.Screen)
	}
	if got.PendingSyncOverrides != nil {
		t.Fatalf("overrides = %+v, want nil", got.PendingSyncOverrides)
	}
	if got.Selection.ClaudePermissionMode != "" {
		t.Fatalf("selection changed: %q", got.Selection.ClaudePermissionMode)
	}
	// Reopening re-seeds from persisted state, discarding the edits.
	got.Cursor = 5
	reopened, _ := got.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(reopened.(Model).View(), "Permission mode: super-yolo") {
		t.Fatalf("edits leaked:\n%s", reopened.(Model).View())
	}
}

func TestClaudeSettingsBackRowReturnsToWelcome(t *testing.T) {
	m := enterAt(claudeSettingsFromWelcome(t, state.InstallState{}), screens.ClaudeSettingsRowBack)
	if m.Screen != ScreenWelcome || m.PendingSyncOverrides != nil {
		t.Fatalf("screen = %v overrides = %+v", m.Screen, m.PendingSyncOverrides)
	}
}

func TestClaudeSettingsHasNoOrchestratorRow(t *testing.T) {
	m := claudeSettingsFromWelcome(t, state.InstallState{Components: withPermissions})
	if strings.Contains(m.View(), "Orchestrator mode") {
		t.Fatalf("orchestrator row must be gone:\n%s", m.View())
	}
	if screens.ClaudeSettingsRowCount != 3 || screens.ClaudeSettingsRowBack != 2 {
		t.Fatalf("rows = %d, back = %d", screens.ClaudeSettingsRowCount, screens.ClaudeSettingsRowBack)
	}
}
