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

func TestOldStateFilesLoadWithEitherOrchestratorModeValue(t *testing.T) {
	for _, tt := range []struct {
		stored string
		want   model.ClaudeOrchestratorMode
	}{
		{"full-delegation", model.ClaudeOrchestratorFullDelegation},
		{"organic", ""},
		{"bogus", ""},
	} {
		t.Run(tt.stored, func(t *testing.T) {
			home := t.TempDir()
			if err := os.MkdirAll(Dir(home), 0o755); err != nil {
				t.Fatal(err)
			}
			raw := `{"installed_agents":["claude-code"],"claude_orchestrator_mode":"` + tt.stored + `","claude_permission_mode":"yolo"}`
			if err := os.WriteFile(Path(home), []byte(raw), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := Read(home)
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			if got.ClaudeOrchestratorMode != tt.want || got.ClaudePermissionMode != "yolo" {
				t.Fatalf("Read = %+v, want orchestrator %q and the permission mode kept", got, tt.want)
			}
			if err := Write(home, got); err != nil {
				t.Fatal(err)
			}
			if has := strings.Contains(mustReadState(t, home), "claude_orchestrator_mode"); has != (tt.want != "") {
				t.Fatalf("key present = %v after rewrite, want %v:\n%s", has, tt.want != "", mustReadState(t, home))
			}
		})
	}
}
