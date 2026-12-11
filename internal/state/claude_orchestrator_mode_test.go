package state

import (
	"os"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func TestRecordClaudeOrchestratorMode(t *testing.T) {
	var s InstallState
	s.RecordClaudeOrchestratorMode("")
	if s.ClaudeOrchestratorMode != "" {
		t.Fatalf("empty must be a no-op, got %q", s.ClaudeOrchestratorMode)
	}
	s.RecordClaudeOrchestratorMode(model.ClaudeOrchestratorFullDelegation)
	if s.ClaudeOrchestratorMode != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("mode = %q", s.ClaudeOrchestratorMode)
	}
	s.RecordClaudeOrchestratorMode("")
	if s.ClaudeOrchestratorMode != model.ClaudeOrchestratorFullDelegation {
		t.Fatal("empty must keep the saved mode")
	}
	s.RecordClaudeOrchestratorMode(model.ClaudeOrchestratorOrganic)
	if s.ClaudeOrchestratorMode != "" {
		t.Fatalf("organic must clear the saved mode, got %q", s.ClaudeOrchestratorMode)
	}
}

func TestClaudeOrchestratorModeRoundTripsAndOmitsWhenOrganic(t *testing.T) {
	home := t.TempDir()
	if err := Write(home, InstallState{InstalledAgents: []string{"claude-code"}}); err != nil {
		t.Fatal(err)
	}
	if raw := mustReadState(t, home); strings.Contains(raw, "claude_orchestrator_mode") {
		t.Fatalf("organic state mentions the mode:\n%s", raw)
	}
	if err := Write(home, InstallState{ClaudeOrchestratorMode: model.ClaudeOrchestratorFullDelegation}); err != nil {
		t.Fatal(err)
	}
	got, err := Read(home)
	if err != nil || got.ClaudeOrchestratorMode != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("Read = %+v, %v", got, err)
	}
}

func mustReadState(t *testing.T, home string) string {
	t.Helper()
	data, err := os.ReadFile(Path(home))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
