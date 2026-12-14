package state

import (
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func TestRecordClaudePermissionMode(t *testing.T) {
	var s InstallState
	s.RecordClaudePermissionMode("")
	if s.ClaudePermissionMode != "" {
		t.Fatalf("empty must be a no-op, got %q", s.ClaudePermissionMode)
	}
	s.RecordClaudePermissionMode(model.ClaudePermissionChuckNorris)
	if s.ClaudePermissionMode != model.ClaudePermissionChuckNorris {
		t.Fatalf("mode = %q", s.ClaudePermissionMode)
	}
	s.RecordClaudePermissionMode("")
	if s.ClaudePermissionMode != model.ClaudePermissionChuckNorris {
		t.Fatal("empty must keep the saved mode")
	}
	s.RecordClaudePermissionMode(model.ClaudePermissionYolo)
	if s.ClaudePermissionMode != model.ClaudePermissionYolo {
		t.Fatalf("mode = %q", s.ClaudePermissionMode)
	}
	s.RecordClaudePermissionMode(model.ClaudePermissionSuperYolo)
	if s.ClaudePermissionMode != "" {
		t.Fatalf("super-yolo must clear the saved mode, got %q", s.ClaudePermissionMode)
	}
}

func TestClaudePermissionModeRoundTripsAndOmitsWhenSuperYolo(t *testing.T) {
	home := t.TempDir()
	var s InstallState
	s.RecordClaudePermissionMode(model.ClaudePermissionSuperYolo)
	if err := Write(home, s); err != nil {
		t.Fatal(err)
	}
	if raw := mustReadState(t, home); strings.Contains(raw, "claude_permission_mode") {
		t.Fatalf("super-yolo state mentions the mode:\n%s", raw)
	}
	for _, mode := range []model.ClaudePermissionMode{model.ClaudePermissionYolo, model.ClaudePermissionChuckNorris} {
		if err := Write(home, InstallState{ClaudePermissionMode: mode}); err != nil {
			t.Fatal(err)
		}
		got, err := Read(home)
		if err != nil || got.ClaudePermissionMode != mode {
			t.Fatalf("Read = %+v, %v; want %q", got, err, mode)
		}
	}
}

func TestMergeAgentsCarriesClaudePermissionMode(t *testing.T) {
	existing := InstallState{ClaudePermissionMode: model.ClaudePermissionChuckNorris}
	merged := MergeAgents(existing, []string{"claude-code"})
	if merged.ClaudePermissionMode != model.ClaudePermissionChuckNorris {
		t.Fatalf("merged mode = %q", merged.ClaudePermissionMode)
	}
}
