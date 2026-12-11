package agenthooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func TestSkillRegistryPreservesExistingClaudeHooks(t *testing.T) {
	adapter, err := agents.NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	path := adapter.SettingsPath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo keep"}]}],"UserPromptSubmit":[{"matcher":"startup","hooks":[{"type":"command","command":"echo existing"}]}]}}`
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	first, err := InstallSkillRegistry(home, adapter)
	if err != nil || !first.Changed {
		t.Fatalf("first install: %+v %v", first, err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"echo keep", "echo existing"} {
		if !strings.Contains(string(before), expected) {
			t.Fatalf("existing hook %q lost: %s", expected, before)
		}
	}
	if strings.Count(string(before), "gentle-claude skill-registry refresh") != 1 {
		t.Fatalf("duplicate refresh: %s", before)
	}
	second, err := InstallSkillRegistry(home, adapter)
	if err != nil || second.Changed {
		t.Fatalf("second install: %+v %v", second, err)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(before) {
		t.Fatalf("repeat changed bytes: %v", err)
	}
}

func TestSkillRegistryRejectsSymlinkWithoutChangingTarget(t *testing.T) {
	for _, agent := range []model.AgentID{model.AgentClaudeCode} {
		t.Run(string(agent), func(t *testing.T) {
			adapter, err := agents.NewAdapter(agent)
			if err != nil {
				t.Fatal(err)
			}
			home := t.TempDir()
			path := adapter.SettingsPath(home)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "target.json")
			const sentinel = `{"hooks":{}}`
			if err := os.WriteFile(target, []byte(sentinel), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, path); err != nil {
				t.Fatal(err)
			}
			if result, err := InstallSkillRegistry(home, adapter); err == nil || result.Changed {
				t.Fatalf("symlink accepted: %+v %v", result, err)
			}
			if after, err := os.ReadFile(target); err != nil || string(after) != sentinel {
				t.Fatalf("target changed: %q %v", after, err)
			}
		})
	}
}

func TestSkillRegistryHooksWithoutSDD(t *testing.T) {
	for _, tc := range []struct {
		agent         model.AgentID
		file, command string
	}{
		{model.AgentClaudeCode, "settings.json", `gentle-claude skill-registry refresh --quiet --no-gitignore --cwd "${CLAUDE_PROJECT_DIR:-$PWD}" || true`},
	} {
		t.Run(string(tc.agent), func(t *testing.T) {
			home := t.TempDir()
			adapter, err := agents.NewAdapter(tc.agent)
			if err != nil {
				t.Fatal(err)
			}
			result, err := InstallSkillRegistry(home, adapter)
			if err != nil {
				t.Fatal(err)
			}
			if !result.Changed || len(result.Files) != 1 {
				t.Fatalf("first install: %+v", result)
			}
			content, err := os.ReadFile(result.Files[0])
			if err != nil {
				t.Fatal(err)
			}
			var document map[string]any
			if err := json.Unmarshal(content, &document); err != nil {
				t.Fatal(err)
			}
			command := tc.command
			if tc.agent == model.AgentClaudeCode && runtime.GOOS == "windows" {
				command = `powershell -NoProfile -Command 'if (Test-Path env:CLAUDE_PROJECT_DIR) { $dir = $env:CLAUDE_PROJECT_DIR } else { $dir = $PWD }; gentle-claude skill-registry refresh --quiet --no-gitignore --cwd "$dir"; exit 0'`
			}
			event := "UserPromptSubmit"
			entries, ok := document["hooks"].(map[string]any)[event].([]any)
			if !ok || len(entries) != 1 || filepath.Base(result.Files[0]) != tc.file {
				t.Fatalf("unexpected hook shape: %s", content)
			}
			hook := entries[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
			if hook["type"] != "command" || hook["command"] != command {
				t.Fatalf("hook = %v, want exact %q", hook, command)
			}
			again, err := InstallSkillRegistry(home, adapter)
			if err != nil {
				t.Fatal(err)
			}
			if again.Changed {
				t.Fatalf("not idempotent: %+v", again)
			}
			for _, malformed := range []string{`{"hooks":[]}`, `{"hooks":{"` + "UserPromptSubmit" + `":{}}}`, `{"permissions":`} {
				if err := os.WriteFile(result.Files[0], []byte(malformed), 0o644); err != nil {
					t.Fatal(err)
				}
				if got, err := InstallSkillRegistry(home, adapter); err == nil || got.Changed {
					t.Fatalf("accepted malformed hook settings %q: %+v %v", malformed, got, err)
				}
				if after, err := os.ReadFile(result.Files[0]); err != nil || string(after) != malformed {
					t.Fatalf("malformed settings changed: %q %v", after, err)
				}
			}
		})
	}
}

func TestSkillRegistrySyncReplacesGentleAIHookWithGentleClaude(t *testing.T) {
	for _, platform := range []string{"linux", "windows"} {
		t.Run(platform, func(t *testing.T) {
			adapter, err := agents.NewAdapter(model.AgentClaudeCode)
			if err != nil {
				t.Fatal(err)
			}
			home := t.TempDir()
			path := adapter.SettingsPath(home)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			seed := map[string]any{"hooks": map[string]any{"UserPromptSubmit": []any{
				map[string]any{"matcher": "", "hooks": []any{
					map[string]any{"type": "command", "command": claudeLegacySkillRegistryCommand},
					map[string]any{"type": "command", "command": "echo keep"},
				}},
				map[string]any{"matcher": "", "hooks": []any{
					map[string]any{"type": "command", "command": claudeLegacyWindowsSkillRegistryCommand},
				}},
			}}}
			raw, err := json.Marshal(seed)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			first, err := installSkillRegistry(home, adapter, platform)
			if err != nil || !first.Changed {
				t.Fatalf("sync: %+v %v", first, err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			text := string(got)
			if strings.Contains(text, "gentle-ai skill-registry") {
				t.Fatalf("old gentle-ai hook left behind:\n%s", text)
			}
			if n := strings.Count(text, strings.ReplaceAll(strings.ReplaceAll(claudeSkillRegistryCommand(platform), `\`, `\\`), `"`, `\"`)); n != 1 {
				t.Fatalf("new hook count = %d, want 1:\n%s", n, text)
			}
			if strings.Count(text, "echo keep") != 1 {
				t.Fatalf("user hook lost:\n%s", text)
			}
			second, err := installSkillRegistry(home, adapter, platform)
			if err != nil || second.Changed {
				t.Fatalf("second sync: %+v %v", second, err)
			}
		})
	}
}
