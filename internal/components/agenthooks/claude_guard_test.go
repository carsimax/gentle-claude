package agenthooks

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func guardEntry() map[string]any {
	return map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{"type": "command", "command": "gentle-claude claude-guard pre-tool-use", "timeout": float64(10)}}}
}

func readHooks(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	hooks, _ := root["hooks"].(map[string]any)
	return hooks
}

func TestSetClaudeGuardHookAddsOneEntryAndKeepsRetainedHooks(t *testing.T) {
	stubGuardBinary(t, "")
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	if _, err := InstallRetainedClaudeHooks(home, adapter); err != nil {
		t.Fatal(err)
	}
	before := readHooks(t, path)
	userPre := map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{"type": "command", "command": "echo keep"}}}
	before["PreToolUse"] = []any{userPre}
	raw, _ := os.ReadFile(path)
	var root map[string]any
	_ = json.Unmarshal(raw, &root)
	root["hooks"] = before
	out, _ := json.Marshal(root)
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}

	first, err := SetClaudeGuardHook(home, adapter, true)
	if err != nil || !first.Changed {
		t.Fatalf("add = %+v, %v", first, err)
	}
	got := readHooks(t, path)
	if want := []any{userPre, guardEntry()}; !reflect.DeepEqual(got["PreToolUse"], want) {
		t.Fatalf("PreToolUse = %v; want %v", got["PreToolUse"], want)
	}
	for _, key := range []string{"Stop", "SessionStart", "SubagentStop"} {
		if !reflect.DeepEqual(got[key], before[key]) {
			t.Fatalf("%s hooks changed: %v vs %v", key, got[key], before[key])
		}
	}
	again, err := SetClaudeGuardHook(home, adapter, true)
	if err != nil || again.Changed {
		t.Fatalf("second add = %+v, %v; want unchanged", again, err)
	}
	if strings.Count(readRaw(t, path), "claude-guard pre-tool-use") != 1 {
		t.Fatal("hook duplicated")
	}

	removed, err := SetClaudeGuardHook(home, adapter, false)
	if err != nil || !removed.Changed {
		t.Fatalf("remove = %+v, %v", removed, err)
	}
	got = readHooks(t, path)
	if !reflect.DeepEqual(got["PreToolUse"], []any{userPre}) {
		t.Fatalf("PreToolUse after remove = %v", got["PreToolUse"])
	}
	for _, key := range []string{"Stop", "SessionStart", "SubagentStop"} {
		if !reflect.DeepEqual(got[key], before[key]) {
			t.Fatalf("%s hooks changed by remove", key)
		}
	}
}

func readRaw(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestSetClaudeGuardHookRemoveDropsEmptiedPreToolUse(t *testing.T) {
	stubGuardBinary(t, "")
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	if _, err := SetClaudeGuardHook(home, adapter, true); err != nil {
		t.Fatal(err)
	}
	if _, err := SetClaudeGuardHook(home, adapter, false); err != nil {
		t.Fatal(err)
	}
	if _, present := readHooks(t, path)["PreToolUse"]; present {
		t.Fatalf("emptied PreToolUse kept:\n%s", readRaw(t, path))
	}
}

func TestSetClaudeGuardHookRemoveWithoutSettingsWritesNothing(t *testing.T) {
	stubGuardBinary(t, "")
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	res, err := SetClaudeGuardHook(home, adapter, false)
	if err != nil || res.Changed {
		t.Fatalf("remove = %+v, %v", res, err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("remove created the settings file")
	}
}

func TestSetClaudeGuardHookKeepsOtherPreToolUseHookInSameGroup(t *testing.T) {
	stubGuardBinary(t, "")
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	seed := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"gentle-ai claude-guard pre-tool-use","timeout":10},{"type":"command","command":"echo keep"}]}]}}`
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SetClaudeGuardHook(home, adapter, false); err != nil {
		t.Fatal(err)
	}
	want := []any{map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{"type": "command", "command": "echo keep"}}}}
	if got := readHooks(t, path)["PreToolUse"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("PreToolUse = %v; want %v", got, want)
	}
}

func stubGuardBinary(t *testing.T, path string) {
	t.Helper()
	restore := guardBinaryPath
	guardBinaryPath = func() string { return path }
	t.Cleanup(func() { guardBinaryPath = restore })
}

func guardCommands(t *testing.T, path string) []string {
	t.Helper()
	var out []string
	groups, _ := readHooks(t, path)["PreToolUse"].([]any)
	for _, g := range groups {
		list, _ := g.(map[string]any)["hooks"].([]any)
		for _, h := range list {
			if cmd, _ := h.(map[string]any)["command"].(string); strings.HasSuffix(cmd, "claude-guard pre-tool-use") {
				out = append(out, cmd)
			}
		}
	}
	return out
}

func TestSetClaudeGuardHookRecordsAbsoluteBinaryPath(t *testing.T) {
	for _, tt := range []struct{ name, bin, want string }{
		{"absolute", "/opt/homebrew/bin/gentle-claude", "/opt/homebrew/bin/gentle-claude claude-guard pre-tool-use"},
		{"spaces are single-quoted", "/Users/a b/bin/gentle-claude", `'/Users/a b/bin/gentle-claude' claude-guard pre-tool-use`},
		{"unresolved falls back to the bare name", "", "gentle-claude claude-guard pre-tool-use"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stubGuardBinary(t, tt.bin)
			home := t.TempDir()
			adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
			if _, err := SetClaudeGuardHook(home, adapter, true); err != nil {
				t.Fatal(err)
			}
			if got := guardCommands(t, path); !reflect.DeepEqual(got, []string{tt.want}) {
				t.Fatalf("guard commands = %q; want %q", got, tt.want)
			}
			if again, err := SetClaudeGuardHook(home, adapter, true); err != nil || again.Changed {
				t.Fatalf("second add = %+v, %v; want unchanged", again, err)
			}
		})
	}
}

func TestSetClaudeGuardHookReplacesOldFormsWithOneEntry(t *testing.T) {
	stubGuardBinary(t, "/opt/homebrew/bin/gentle-claude")
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	seed := `{"hooks":{"PreToolUse":[` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"gentle-ai claude-guard pre-tool-use","timeout":10}]},` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"/old/place/gentle-ai claude-guard pre-tool-use","timeout":10},{"type":"command","command":"echo keep"}]}]}}`
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := SetClaudeGuardHook(home, adapter, true)
	if err != nil || !res.Changed {
		t.Fatalf("sync = %+v, %v; want changed", res, err)
	}
	if got := guardCommands(t, path); !reflect.DeepEqual(got, []string{"/opt/homebrew/bin/gentle-claude claude-guard pre-tool-use"}) {
		t.Fatalf("guard commands = %q; want exactly the absolute-path entry", got)
	}
	if !strings.Contains(readRaw(t, path), "echo keep") {
		t.Fatal("user hook lost")
	}
}

func TestSetClaudeGuardHookRemovesEveryForm(t *testing.T) {
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	seed := `{"hooks":{"PreToolUse":[` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"gentle-ai claude-guard pre-tool-use","timeout":10}]},` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"\"/a b/gentle-ai\" claude-guard pre-tool-use","timeout":10}]},` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"'/a b/gentle-ai' claude-guard pre-tool-use","timeout":10}]},` +
		`{"matcher":"Bash","hooks":[{"type":"command","command":"/opt/bin/gentle-ai claude-guard pre-tool-use","timeout":10},{"type":"command","command":"echo keep"}]}]}}`
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	if res, err := SetClaudeGuardHook(home, adapter, false); err != nil || !res.Changed {
		t.Fatalf("remove = %+v, %v", res, err)
	}
	if got := guardCommands(t, path); len(got) != 0 {
		t.Fatalf("guard entries left: %q", got)
	}
	if !strings.Contains(readRaw(t, path), "echo keep") {
		t.Fatal("user hook lost")
	}
}

func TestClaudeGuardCommandQuotesShellMetacharacters(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell quoting")
	}
	for _, bin := range []string{
		"/opt/homebrew/bin/gentle-claude", "/Users/a b/gentle-claude", "/tmp/$HOME/gentle-claude", "/tmp/a&b/gentle-claude",
		"/tmp/it's/gentle-claude", `/tmp/say "hi"/gentle-claude`, "/tmp/`id`/gentle-claude", "/tmp/(x)/gentle-claude", "/tmp/a;b/gentle-claude",
	} {
		stubGuardBinary(t, bin)
		command := claudeGuardCommand()
		if !IsClaudeGuardCommand(command) {
			t.Fatalf("%q does not match its own command %q", bin, command)
		}
		prefix := strings.TrimSuffix(command, " claude-guard pre-tool-use")
		out, err := exec.Command("sh", "-c", "printf %s "+prefix).Output()
		if err != nil || string(out) != bin {
			t.Fatalf("shell word of %q = %q, %v; want %q", command, out, err, bin)
		}
	}
	stubGuardBinary(t, "/opt/homebrew/bin/gentle-claude")
	if got := claudeGuardCommand(); got != "/opt/homebrew/bin/gentle-claude claude-guard pre-tool-use" {
		t.Fatalf("safe path must stay bare, got %q", got)
	}
}

func TestIsClaudeGuardCommandMatchesOnlyGentleClaudeOrAliasBinary(t *testing.T) {
	for command, want := range map[string]bool{
		"gentle-claude claude-guard pre-tool-use":                   true,
		"/opt/homebrew/bin/gentle-claude claude-guard pre-tool-use": true,
		`'C:\bin\gentle-claude.exe' claude-guard pre-tool-use`:      true,
		"env FOO=1 gentle-claude claude-guard pre-tool-use":         false,
		"my-gentle-claude claude-guard pre-tool-use":                false,
		"gentle-ai claude-guard pre-tool-use":                       true,
		"/opt/homebrew/bin/gentle-ai claude-guard pre-tool-use":     true,
		`"/Users/a b/gentle-ai" claude-guard pre-tool-use`:          true,
		`'/Users/a b/gentle-ai' claude-guard pre-tool-use`:          true,
		`'/tmp/it'\''s/gentle-ai' claude-guard pre-tool-use`:        true,
		`'C:\bin\gentle-ai.exe' claude-guard pre-tool-use`:          true,
		"/usr/bin/other claude-guard pre-tool-use":                  false,
		"env FOO=1 gentle-ai claude-guard pre-tool-use":             false,
		"nice gentle-ai claude-guard pre-tool-use":                  false,
		"gentle-ai claude-guard pre-tool-use --extra":               false,
		"my-gentle-ai claude-guard pre-tool-use":                    false,
		"claude-guard pre-tool-use":                                 false,
	} {
		if got := IsClaudeGuardCommand(command); got != want {
			t.Errorf("IsClaudeGuardCommand(%q) = %v; want %v", command, got, want)
		}
	}
}

func TestSetClaudeGuardHookKeepsUserHooksThatOnlyLookSimilar(t *testing.T) {
	stubGuardBinary(t, "/opt/homebrew/bin/gentle-claude")
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	seed := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[` +
		`{"type":"command","command":"/usr/bin/other claude-guard pre-tool-use"},` +
		`{"type":"command","command":"env FOO=1 gentle-ai claude-guard pre-tool-use"}]}]}}`
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{true, false} {
		if _, err := SetClaudeGuardHook(home, adapter, enabled); err != nil {
			t.Fatal(err)
		}
		raw := readRaw(t, path)
		if !strings.Contains(raw, "/usr/bin/other claude-guard") || !strings.Contains(raw, "env FOO=1 gentle-ai claude-guard") {
			t.Fatalf("enabled=%v dropped a user hook:\n%s", enabled, raw)
		}
	}
}

func TestGuardBinaryResolutionPrefersGentleClaudeAndKeepsAlias(t *testing.T) {
	lookup := func(found map[string]string) func(string) (string, error) {
		return func(name string) (string, error) {
			if p, ok := found[name]; ok {
				return p, nil
			}
			return "", exec.ErrNotFound
		}
	}
	exe := func(p string) func() (string, error) { return func() (string, error) { return p, nil } }
	for _, tt := range []struct {
		name  string
		found map[string]string
		exe   string
		want  string
	}{
		{"gentle-claude on PATH wins over the alias", map[string]string{"gentle-claude": "/bin/gentle-claude", "gentle-ai": "/bin/gentle-ai"}, "", "/bin/gentle-claude"},
		{"alias on PATH is still accepted", map[string]string{"gentle-ai": "/bin/gentle-ai"}, "", "/bin/gentle-ai"},
		{"running gentle-claude executable", nil, "/x/gentle-claude", "/x/gentle-claude"},
		{"running gentle-claude.exe executable", nil, "/x/gentle-claude.exe", "/x/gentle-claude.exe"},
		{"running alias executable", nil, "/x/gentle-ai", "/x/gentle-ai"},
		{"running alias.exe executable", nil, "/x/gentle-ai.exe", "/x/gentle-ai.exe"},
		{"other executable is not recorded", nil, "/x/other.test", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			want := tt.want
			if len(tt.found) > 0 {
				// A PATH hit is made absolute, which adds a drive letter on Windows.
				abs, err := filepath.Abs(want)
				if err != nil {
					t.Fatal(err)
				}
				want = abs
			}
			if got := resolveGuardBinary(lookup(tt.found), exe(tt.exe)); got != want {
				t.Fatalf("resolveGuardBinary = %q; want %q", got, want)
			}
		})
	}
}

func TestSetClaudeGuardHookMigratesAliasEntryToGentleClaude(t *testing.T) {
	stubGuardBinary(t, "")
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	seed := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"gentle-ai claude-guard pre-tool-use","timeout":10},{"type":"command","command":"echo keep"}]}]}}`
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	if res, err := SetClaudeGuardHook(home, adapter, true); err != nil || !res.Changed {
		t.Fatalf("sync = %+v, %v; want changed", res, err)
	}
	if got := guardCommands(t, path); !reflect.DeepEqual(got, []string{"gentle-claude claude-guard pre-tool-use"}) {
		t.Fatalf("guard commands = %q; want only the gentle-claude entry", got)
	}
	if !strings.Contains(readRaw(t, path), "echo keep") {
		t.Fatal("user hook lost")
	}
}
