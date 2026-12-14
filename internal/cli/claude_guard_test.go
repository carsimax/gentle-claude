package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRunClaudeGuardPreToolUse(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":"git reset --hard"}}`)
	if err := RunClaudeGuard([]string{"pre-tool-use"}, in, &out); err != nil {
		t.Fatal(err)
	}
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"gentle-ai yolo mode: git reset --hard discards uncommitted work"}}` + "\n"
	if out.String() != want {
		t.Fatalf("output = %q; want %q", out.String(), want)
	}

	out.Reset()
	if err := RunClaudeGuard([]string{"pre-tool-use"}, strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":"git status"}}`), &out); err != nil || out.Len() != 0 {
		t.Fatalf("pass case = %v, %q; want silent", err, out.String())
	}
	if err := RunClaudeGuard([]string{"pre-tool-use"}, strings.NewReader(`garbage`), &out); err != nil || out.Len() != 0 {
		t.Fatalf("malformed = %v, %q; want silent success", err, out.String())
	}
	if err := RunClaudeGuard([]string{"bogus"}, strings.NewReader(""), &out); err == nil {
		t.Fatal("unknown subcommand must be rejected")
	}
	if err := RunClaudeGuard(nil, strings.NewReader(""), &out); err == nil {
		t.Fatal("missing subcommand must be rejected")
	}
}

func readClaudeSettings(t *testing.T, home string) string {
	t.Helper()
	raw, err := os.ReadFile(claudeSettingsPath(home))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestYoloModeInstallsAndRemovesGuardHookKeepingRetainedHooks(t *testing.T) {
	home := stubClaudeModeHome(t)
	const guard = "claude-guard pre-tool-use"

	claudeModeInstall(t, "--permission-mode", "yolo")
	settings := readClaudeSettings(t, home)
	if strings.Count(settings, guard) != 1 || !strings.Contains(settings, `"matcher": "Bash"`) {
		t.Fatalf("yolo install must add one guard hook:\n%s", settings)
	}
	retained := []string{"gentle-claude review stop-hook --agent claude-code", "gentle-claude telemetry runtime claude --json"}
	for _, want := range retained {
		if !strings.Contains(settings, want) {
			t.Fatalf("retained hook %q missing:\n%s", want, settings)
		}
	}

	claudeModeSync(t, "--permission-mode", "yolo")
	if got := readClaudeSettings(t, home); strings.Count(got, guard) != 1 {
		t.Fatalf("re-sync duplicated the guard:\n%s", got)
	}

	for _, mode := range []string{"super-yolo", "chuck-norris"} {
		claudeModeSync(t, "--permission-mode", "yolo")
		claudeModeSync(t, "--permission-mode", mode)
		got := readClaudeSettings(t, home)
		if strings.Contains(got, guard) {
			t.Fatalf("%s must remove the guard hook:\n%s", mode, got)
		}
		for _, want := range retained {
			if !strings.Contains(got, want) {
				t.Fatalf("%s removed retained hook %q:\n%s", mode, want, got)
			}
		}
	}
}
