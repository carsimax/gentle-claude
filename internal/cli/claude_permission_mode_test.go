package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/state"
)

func claudeSettingsPath(home string) string { return filepath.Join(home, ".claude", "settings.json") }

func claudeDeny(t *testing.T, home string) (map[string]any, []any) {
	t.Helper()
	raw, err := os.ReadFile(claudeSettingsPath(home))
	if err != nil {
		t.Fatal(err)
	}
	var settings map[string]any
	if err := json.Unmarshal(raw, &settings); err != nil {
		t.Fatal(err)
	}
	perms, _ := settings["permissions"].(map[string]any)
	deny, _ := perms["deny"].([]any)
	return settings, deny
}

func persistedPermissionMode(t *testing.T, home string) model.ClaudePermissionMode {
	t.Helper()
	s, err := state.Read(home)
	if err != nil {
		t.Fatal(err)
	}
	return s.ClaudePermissionMode
}

func TestPermissionModeFlagParsing(t *testing.T) {
	install, err := ParseInstallFlags([]string{"--permission-mode", "chuck-norris"})
	if err != nil || install.ClaudePermissionMode != "chuck-norris" {
		t.Fatalf("install flags = %+v, %v", install, err)
	}
	sync, err := ParseSyncFlags([]string{"--permission-mode=yolo"})
	if err != nil || sync.ClaudePermissionMode != "yolo" {
		t.Fatalf("sync flags = %+v, %v", sync, err)
	}
	var help strings.Builder
	PrintInstallHelp(&help)
	PrintSyncHelp(&help)
	if strings.Count(help.String(), "--permission-mode yolo|super-yolo|chuck-norris") != 2 {
		t.Fatalf("both helps must document the flag:\n%s", help.String())
	}
	for _, parse := range []func() error{
		func() error { _, err := ParseInstallFlags([]string{"--permission-mode", "bogus"}); return err },
		func() error { _, err := ParseSyncFlags([]string{"--permission-mode", "bogus"}); return err },
		func() error { _, err := ParseSyncFlags([]string{"--permission-mode", ""}); return err },
	} {
		if err := parse(); err == nil || !strings.Contains(err.Error(), "chuck-norris") {
			t.Fatalf("invalid value error = %v", err)
		}
	}
}

func TestPermissionModeInvalidValueWritesNothing(t *testing.T) {
	home := stubClaudeModeHome(t)
	if _, err := RunInstall([]string{"--agent", "claude-code", "--component", "persona", "--scope", "global", "--permission-mode", "bogus"}, macOSDetectionResult()); err == nil {
		t.Fatal("install must reject an invalid permission mode")
	}
	if _, err := RunSync([]string{"--agent", "claude-code", "--permission-mode", "bogus"}); err == nil {
		t.Fatal("sync must reject an invalid permission mode")
	}
	entries, _ := os.ReadDir(home)
	if len(entries) != 0 {
		t.Fatalf("rejected value wrote files: %v", entries)
	}
}

func TestPermissionModeInstallSyncLifecycle(t *testing.T) {
	home := stubClaudeModeHome(t)

	// Persona-only install: an explicit mode must still apply permissions.
	claudeModeInstall(t, "--permission-mode", "chuck-norris")
	settings, deny := claudeDeny(t, home)
	perms := settings["permissions"].(map[string]any)
	if perms["defaultMode"] != "bypassPermissions" || len(deny) != 0 {
		t.Fatalf("chuck-norris install settings = %v", settings)
	}
	if got := persistedPermissionMode(t, home); got != model.ClaudePermissionChuckNorris {
		t.Fatalf("persisted = %q", got)
	}

	// Sync without the flag keeps the saved mode.
	claudeModeSync(t)
	if _, deny := claudeDeny(t, home); len(deny) != 0 {
		t.Fatalf("plain sync restored guards: %v", deny)
	}
	if got := persistedPermissionMode(t, home); got != model.ClaudePermissionChuckNorris {
		t.Fatalf("plain sync lost the mode: %q", got)
	}

	// Switching back re-adds gentle-ai deny entries and clears the state key.
	claudeModeSync(t, "--permission-mode", "super-yolo")
	if _, deny := claudeDeny(t, home); len(deny) == 0 {
		t.Fatal("super-yolo must re-add the gentle-ai deny list")
	}
	if got := persistedPermissionMode(t, home); got != "" {
		t.Fatalf("super-yolo must not be persisted, got %q", got)
	}
	raw, _ := os.ReadFile(state.Path(home))
	if strings.Contains(string(raw), "claude_permission_mode") {
		t.Fatalf("state mentions the mode:\n%s", raw)
	}

	claudeModeSync(t, "--permission-mode", "yolo")
	if got := persistedPermissionMode(t, home); got != model.ClaudePermissionYolo {
		t.Fatalf("persisted = %q", got)
	}
	if _, deny := claudeDeny(t, home); len(deny) == 0 {
		t.Fatal("yolo keeps the gentle-ai deny list")
	}
}

func TestPlainInstallDoesNotApplyPermissionsOrPersistMode(t *testing.T) {
	home := stubClaudeModeHome(t)
	claudeModeInstall(t)
	if raw, err := os.ReadFile(claudeSettingsPath(home)); err == nil && strings.Contains(string(raw), "bypassPermissions") {
		t.Fatalf("persona-only install without a mode must not write permissions:\n%s", raw)
	}
	if got := persistedPermissionMode(t, home); got != "" {
		t.Fatalf("persisted = %q", got)
	}
}
