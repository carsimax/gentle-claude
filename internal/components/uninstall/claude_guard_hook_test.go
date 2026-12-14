package uninstall

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func TestFullAgentClaudeRemovesYoloGuardHookOnly(t *testing.T) {
	homeDir := t.TempDir()
	svc, err := NewService(homeDir, t.TempDir(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	adapter, _ := svc.registry.Get(model.AgentClaudeCode)
	settingsPath := adapter.SettingsPath(homeDir)
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	initial := `{"hooks":{"PreToolUse":[` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"gentle-ai claude-guard pre-tool-use","timeout":10}]},` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"echo pre keep"}]}]}}`
	if err := os.WriteFile(settingsPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	built, err := svc.buildPlan([]model.AgentID{adapter.Agent()}, withoutComponent(fullAgentRemovalComponents, model.ComponentSDD))
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range built.operations {
		if op.typeID == opRewriteFile && op.path == settingsPath {
			if _, _, err := op.apply(op.path); err != nil {
				t.Fatal(err)
			}
		}
	}
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if text := string(raw); strings.Contains(text, "claude-guard") || !strings.Contains(text, "echo pre keep") {
		t.Fatalf("want only the guard hook removed:\n%s", text)
	}
}

func TestFullAgentClaudeRemovesAbsolutePathGuardHook(t *testing.T) {
	homeDir := t.TempDir()
	svc, err := NewService(homeDir, t.TempDir(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	adapter, _ := svc.registry.Get(model.AgentClaudeCode)
	settingsPath := adapter.SettingsPath(homeDir)
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	initial := `{"hooks":{"PreToolUse":[` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"/opt/homebrew/bin/gentle-ai claude-guard pre-tool-use","timeout":10}]},` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"\"/a b/gentle-ai\" claude-guard pre-tool-use","timeout":10}]},` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"echo pre keep"}]}]}}`
	if err := os.WriteFile(settingsPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	built, err := svc.buildPlan([]model.AgentID{adapter.Agent()}, withoutComponent(fullAgentRemovalComponents, model.ComponentSDD))
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range built.operations {
		if op.typeID == opRewriteFile && op.path == settingsPath {
			if _, _, err := op.apply(op.path); err != nil {
				t.Fatal(err)
			}
		}
	}
	raw, _ := os.ReadFile(settingsPath)
	if text := string(raw); strings.Contains(text, "claude-guard") || !strings.Contains(text, "echo pre keep") {
		t.Fatalf("want every guard form removed and the user hook kept:\n%s", text)
	}
}

func TestFullAgentClaudeKeepsNonGentleAIGuardLookalikes(t *testing.T) {
	homeDir := t.TempDir()
	svc, err := NewService(homeDir, t.TempDir(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	adapter, _ := svc.registry.Get(model.AgentClaudeCode)
	settingsPath := adapter.SettingsPath(homeDir)
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	initial := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[` +
		`{"type":"command","command":"/usr/bin/other claude-guard pre-tool-use"},` +
		`{"type":"command","command":"gentle-ai claude-guard pre-tool-use"}]}]}}`
	if err := os.WriteFile(settingsPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	built, err := svc.buildPlan([]model.AgentID{adapter.Agent()}, withoutComponent(fullAgentRemovalComponents, model.ComponentSDD))
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range built.operations {
		if op.typeID == opRewriteFile && op.path == settingsPath {
			if _, _, err := op.apply(op.path); err != nil {
				t.Fatal(err)
			}
		}
	}
	raw, _ := os.ReadFile(settingsPath)
	if text := string(raw); !strings.Contains(text, "/usr/bin/other claude-guard") || strings.Contains(text, "gentle-ai claude-guard") {
		t.Fatalf("want only the gentle-ai guard removed:\n%s", text)
	}
}
