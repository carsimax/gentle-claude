package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
	"github.com/gentleman-programming/gentle-ai/v5/internal/tui/screens"
)

// TestWelcomeRouteEveryEntry pins the welcome menu after the gentle-shell
// entry was removed: the 13 options, their order, their rendering and the
// screen each one routes to.
func TestWelcomeRouteEveryEntry(t *testing.T) {
	base := NewModel(system.DetectionResult{}, "dev")
	opts := screens.WelcomeOptions(base.UpdateResults, base.UpdateCheckDone, base.hasAgentBuilderEngines())

	if len(opts) != 13 {
		t.Fatalf("WelcomeOptions() len = %d, want 13; got %v", len(opts), opts)
	}
	if opts[0] != "Start installation" {
		t.Fatalf("first option = %q, want %q", opts[0], "Start installation")
	}
	if opts[len(opts)-1] != "Quit" {
		t.Fatalf("last option = %q, want %q", opts[len(opts)-1], "Quit")
	}

	wantScreens := []Screen{
		ScreenDetection,
		ScreenUpgrade,
		ScreenSync,
		ScreenUpgradeSync,
		ScreenModelConfig,
		ScreenClaudeSettings,
		ScreenCustomAgents,
		ScreenBackups,
		ScreenReviewStoreResetConfirm,
		ScreenReviewMode,
		ScreenUninstallMode,
		ScreenCommunityTools,
	}
	quitIndex := len(wantScreens)
	if len(opts) != len(wantScreens)+1 {
		t.Fatalf("test table out of sync with options: %d options, %d screens", len(opts), len(wantScreens))
	}

	for idx, label := range opts {
		m := NewModel(system.DetectionResult{}, "dev")
		m.Screen = ScreenWelcome
		m.Cursor = idx

		if got := m.optionCount(); got != len(opts) {
			t.Fatalf("optionCount() = %d, want %d", got, len(opts))
		}
		if view := m.View(); !strings.Contains(view, label) {
			t.Fatalf("View() does not contain option %q", label)
		}

		updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		state := updated.(Model)

		if idx == quitIndex {
			if label != "Quit" {
				t.Fatalf("index %d label = %q, want Quit", idx, label)
			}
			if cmd == nil {
				t.Fatalf("index %d (Quit): expected a quit command", idx)
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Fatalf("index %d (Quit): command did not produce tea.QuitMsg", idx)
			}
			continue
		}
		if state.Screen != wantScreens[idx] {
			t.Fatalf("index %d (%q): screen = %v, want %v", idx, label, state.Screen, wantScreens[idx])
		}
		if wantScreens[idx] == ScreenReviewStoreResetConfirm && cmd == nil {
			t.Fatalf("index %d (%q): expected the survey command", idx, label)
		}
	}
}
