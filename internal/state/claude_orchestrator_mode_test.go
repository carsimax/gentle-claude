package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeLegacyState(t *testing.T, home string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(Path(home)), 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"installed_agents":["claude-code"],"claude_orchestrator_mode":"full-delegation","claude_permission_mode":"yolo"}`
	if err := os.WriteFile(Path(home), []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLegacyClaudeOrchestratorModeLoadsAndIsDroppedOnNextWrite(t *testing.T) {
	home := t.TempDir()
	writeLegacyState(t, home)

	got, err := Read(home)
	if err != nil {
		t.Fatalf("legacy key must load without error: %v", err)
	}
	if len(got.InstalledAgents) != 1 || got.ClaudePermissionMode != "yolo" {
		t.Fatalf("other fields must survive: %+v", got)
	}

	if err := Write(home, got); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(Path(home))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "claude_orchestrator_mode") {
		t.Fatalf("next write must drop the legacy key:\n%s", raw)
	}
	if !strings.Contains(string(raw), "claude_permission_mode") {
		t.Fatalf("write must keep unrelated fields:\n%s", raw)
	}
}

func TestLegacyClaudeOrchestratorModeSurvivesMergeAgentsWithoutLeaking(t *testing.T) {
	home := t.TempDir()
	writeLegacyState(t, home)
	got, err := Read(home)
	if err != nil {
		t.Fatal(err)
	}
	if err := Write(home, MergeAgents(got, []string{"cursor"})); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(Path(home))
	if strings.Contains(string(raw), "claude_orchestrator_mode") {
		t.Fatalf("merged write must drop the legacy key:\n%s", raw)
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
