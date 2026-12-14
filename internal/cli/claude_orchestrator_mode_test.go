package cli

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
	"github.com/carsimax/gentle-claude/v5/internal/state"
)

// fullDelegationHeading is the heading of the section full-delegation installs;
// legacyFullDelegationHeading is what a pre-removal install left in a routing block.
const (
	fullDelegationHeading       = "### Delegation mode: full-delegation"
	legacyFullDelegationHeading = "### Orchestrator workflow mode: full delegation"
)

func stubClaudeModeHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	restoreHome, restoreCommand := osUserHomeDir, runCommand
	t.Cleanup(func() { osUserHomeDir, runCommand = restoreHome, restoreCommand })
	osUserHomeDir = func() (string, error) { return home, nil }
	runCommand = func(string, ...string) error { return nil }
	return home
}

func claudeModeInstall(t *testing.T, extra ...string) {
	t.Helper()
	args := append([]string{"--agent", "claude-code", "--component", "persona", "--scope", "global"}, extra...)
	if _, err := RunInstall(args, macOSDetectionResult()); err != nil {
		t.Fatalf("RunInstall(%v) error = %v", args, err)
	}
}

func claudeModeSync(t *testing.T, extra ...string) {
	t.Helper()
	args := append([]string{"--agent", "claude-code", "--scope", "global"}, extra...)
	if _, err := RunSync(args); err != nil {
		t.Fatalf("RunSync(%v) error = %v", args, err)
	}
}

func claudeMD(t *testing.T, home string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, ".claude", "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func stateText(t *testing.T, home string) string {
	t.Helper()
	raw, err := os.ReadFile(state.Path(home))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func persistedClaudeMode(t *testing.T, home string) model.ClaudeOrchestratorMode {
	t.Helper()
	s, err := state.Read(home)
	if err != nil {
		t.Fatal(err)
	}
	return s.ClaudeOrchestratorMode
}

func TestOrchestratorModeFlagParsing(t *testing.T) {
	install, err := ParseInstallFlags([]string{"--orchestrator-mode", "full-delegation"})
	if err != nil || install.ClaudeOrchestratorMode != "full-delegation" {
		t.Fatalf("install flags = %+v, %v", install, err)
	}
	sync, err := ParseSyncFlags([]string{"--orchestrator-mode=organic"})
	if err != nil || sync.ClaudeOrchestratorMode != "organic" {
		t.Fatalf("sync flags = %+v, %v", sync, err)
	}
	var help strings.Builder
	PrintInstallHelp(&help)
	PrintSyncHelp(&help)
	if strings.Count(help.String(), "--orchestrator-mode organic|full-delegation") != 2 {
		t.Fatalf("both helps must document the flag:\n%s", help.String())
	}
}

// captureStderr returns what fn writes to os.Stderr.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	previous := os.Stderr
	os.Stderr = w
	done := make(chan string)
	go func() {
		data, _ := io.ReadAll(r)
		done <- string(data)
	}()
	func() {
		defer func() { os.Stderr = previous }()
		fn()
	}()
	_ = w.Close()
	return <-done
}

func TestOrchestratorModeFlagRejectsInvalidValues(t *testing.T) {
	for _, v := range []string{"bogus", "", "FULL-DELEGATION", "full_delegation"} {
		want := `invalid Claude orchestrator mode "` + v + `" (valid values: organic, full-delegation)`
		if _, err := ParseSyncFlags([]string{"--orchestrator-mode", v}); err == nil || err.Error() != want {
			t.Fatalf("sync %q: err=%v want %q", v, err, want)
		}
		if _, err := ParseInstallFlags([]string{"--orchestrator-mode", v}); err == nil || err.Error() != want {
			t.Fatalf("install %q: err=%v want %q", v, err, want)
		}
	}
}

func TestOrchestratorModeFlagNoLongerWarns(t *testing.T) {
	stderr := captureStderr(t, func() {
		for _, v := range []string{"organic", "full-delegation"} {
			if _, err := ParseSyncFlags([]string{"--orchestrator-mode", v}); err != nil {
				t.Errorf("sync %q: %v", v, err)
			}
			if _, err := ParseInstallFlags([]string{"--orchestrator-mode", v}); err != nil {
				t.Errorf("install %q: %v", v, err)
			}
		}
	})
	if stderr != "" {
		t.Fatalf("the flag must not warn, stderr = %q", stderr)
	}
	var help strings.Builder
	PrintInstallHelp(&help)
	PrintSyncHelp(&help)
	if strings.Contains(strings.ToLower(help.String()), "deprecated") && strings.Contains(help.String(), "organic is the only orchestrator workflow") {
		t.Fatalf("help still says the flag is ignored:\n%s", help.String())
	}
}

func TestOrchestratorModeInstallSyncLifecycle(t *testing.T) {
	home := stubClaudeModeHome(t)

	claudeModeInstall(t)
	organic := claudeMD(t, home)
	if strings.Contains(organic, fullDelegationHeading) {
		t.Fatal("default install must not carry the full-delegation section")
	}
	if strings.Contains(stateText(t, home), "claude_orchestrator_mode") {
		t.Fatalf("state must not mention the mode when organic:\n%s", stateText(t, home))
	}

	claudeModeInstall(t, "--orchestrator-mode", "full-delegation")
	full := claudeMD(t, home)
	if strings.Count(full, fullDelegationHeading) != 1 {
		t.Fatal("install --orchestrator-mode full-delegation must write the section once")
	}
	if got := persistedClaudeMode(t, home); got != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("persisted mode = %q", got)
	}

	claudeModeSync(t)
	if claudeMD(t, home) != full || persistedClaudeMode(t, home) != model.ClaudeOrchestratorFullDelegation {
		t.Fatal("sync without the flag must keep the persisted mode and change nothing")
	}
	claudeModeInstall(t)
	if claudeMD(t, home) != full || persistedClaudeMode(t, home) != model.ClaudeOrchestratorFullDelegation {
		t.Fatal("install without the flag must keep the persisted mode")
	}

	claudeModeSync(t, "--orchestrator-mode", "organic")
	if got := claudeMD(t, home); got != organic {
		t.Fatal("sync --orchestrator-mode organic must restore the organic bytes")
	}
	if got := persistedClaudeMode(t, home); got != "" {
		t.Fatalf("organic must clear the persisted mode, got %q", got)
	}
	if strings.Contains(stateText(t, home), "claude_orchestrator_mode") {
		t.Fatal("organic state must omit the key")
	}

	claudeModeSync(t, "--orchestrator-mode", "full-delegation")
	if claudeMD(t, home) != full || persistedClaudeMode(t, home) != model.ClaudeOrchestratorFullDelegation {
		t.Fatal("sync --orchestrator-mode full-delegation must write the section and persist the mode")
	}
	claudeModeSync(t, "--orchestrator-mode", "full-delegation")
	if claudeMD(t, home) != full {
		t.Fatal("a repeated sync must not change CLAUDE.md")
	}
}

func TestSyncModeSwitchPreservesUserContent(t *testing.T) {
	home := stubClaudeModeHome(t)
	claudeModeInstall(t)
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	organic := claudeMD(t, home)
	withUser := "USER-TOP keep me\n\n" + organic + "\nUSER-BOTTOM keep me\n"
	if err := os.WriteFile(path, []byte(withUser), 0o644); err != nil {
		t.Fatal(err)
	}

	claudeModeSync(t, "--orchestrator-mode", "full-delegation")
	full := claudeMD(t, home)
	if !strings.HasPrefix(full, "USER-TOP keep me\n\n") || !strings.HasSuffix(full, "\nUSER-BOTTOM keep me\n") || strings.Count(full, fullDelegationHeading) != 1 {
		t.Fatalf("switch to full-delegation lost user text or the section:\n%s", full)
	}
	claudeModeSync(t, "--orchestrator-mode", "organic")
	if got := claudeMD(t, home); got != withUser {
		t.Fatalf("switch back must restore the file byte for byte:\n%s", got)
	}
}

func TestInstallOfRejectedOrchestratorModeDoesNotMutate(t *testing.T) {
	home := stubClaudeModeHome(t)
	claudeModeInstall(t, "--orchestrator-mode", "full-delegation")
	statePath := state.Path(home)
	mdPath := filepath.Join(home, ".claude", "CLAUDE.md")
	stateBefore, mdBefore := fileSHA256(t, statePath), fileSHA256(t, mdPath)

	if _, err := RunSync([]string{"--agent", "claude-code", "--scope", "global", "--orchestrator-mode", "bogus"}); err == nil || !strings.Contains(err.Error(), "organic") {
		t.Fatalf("sync with an invalid --orchestrator-mode must fail naming the values, got %v", err)
	}
	if _, err := RunInstall([]string{"--agent", "claude-code", "--component", "persona", "--scope", "global", "--orchestrator-mode", "bogus"}, macOSDetectionResult()); err == nil {
		t.Fatal("install with an invalid --orchestrator-mode must fail")
	}
	if fileSHA256(t, statePath) != stateBefore || fileSHA256(t, mdPath) != mdBefore {
		t.Fatal("a rejected value must leave state and CLAUDE.md unchanged")
	}
}

func TestRestoreClaudeOrchestratorModeExplicitWinsAndUnsetInherits(t *testing.T) {
	saved := state.InstallState{ClaudeOrchestratorMode: model.ClaudeOrchestratorFullDelegation}
	sel := model.Selection{}
	restoreClaudeOrchestratorMode(&sel, saved)
	if sel.ClaudeOrchestratorMode != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("unset should inherit, got %q", sel.ClaudeOrchestratorMode)
	}
	sel = model.Selection{ClaudeOrchestratorMode: model.ClaudeOrchestratorOrganic}
	restoreClaudeOrchestratorMode(&sel, saved)
	if sel.ClaudeOrchestratorMode != model.ClaudeOrchestratorOrganic {
		t.Fatalf("explicit organic must win, got %q", sel.ClaudeOrchestratorMode)
	}
	sel = model.Selection{}
	restoreClaudeOrchestratorMode(&sel, state.InstallState{ClaudeOrchestratorMode: "bogus"})
	if sel.ClaudeOrchestratorMode != "" {
		t.Fatalf("hand-edited invalid value must not be restored, got %q", sel.ClaudeOrchestratorMode)
	}
}

func TestSyncMigratesPreRemovalFullDelegationInstallToTheNewSection(t *testing.T) {
	home := stubClaudeModeHome(t)
	claudeModeInstall(t)
	organic := claudeMD(t, home)
	claudeModeSync(t, "--orchestrator-mode", "full-delegation")
	full := claudeMD(t, home)
	claudeModeSync(t, "--orchestrator-mode", "organic")

	// A pre-removal install: a managed routing section ends with the old full
	// delegation text and state.json carries the saved mode.
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	legacy := organic + "\n<!-- gentle-ai:agent-routing -->\nrouting text\n\n" + legacyFullDelegationHeading + "\n\nYou are a COORDINATOR in full delegation mode: you never implement.\n<!-- /gentle-ai:agent-routing -->\n"
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	legacyState := strings.Replace(stateText(t, home), "{", "{\n  \"claude_orchestrator_mode\": \"full-delegation\",", 1)
	if err := os.WriteFile(state.Path(home), []byte(legacyState), 0o644); err != nil {
		t.Fatal(err)
	}

	claudeModeSync(t)

	got := claudeMD(t, home)
	if strings.Contains(got, "COORDINATOR") || strings.Contains(got, legacyFullDelegationHeading) || strings.Contains(got, "<!-- gentle-ai:agent-routing -->") {
		t.Fatalf("sync must drop the stale routing section and its full delegation text:\n%s", got)
	}
	if got != full {
		t.Fatalf("a saved full-delegation must render the new section byte for byte:\n%s", got)
	}
	if persistedClaudeMode(t, home) != model.ClaudeOrchestratorFullDelegation {
		t.Fatal("the saved mode must survive the sync")
	}
}

func TestLegacyFullDelegationMigrationPreservesUserContentAndIsIdempotent(t *testing.T) {
	home := stubClaudeModeHome(t)
	claudeModeInstall(t)
	organic := claudeMD(t, home)

	const (
		top    = "USER-LINE-TOP keep me"
		middle = "USER-LINE-MIDDLE keep me"
		bottom = "USER-LINE-BOTTOM keep me"
	)
	legacy := top + "\n\n" + organic + "\n<!-- gentle-ai:agent-routing -->\n\n" + legacyFullDelegationHeading + "\n\nYou are a COORDINATOR in full delegation mode: you never implement.\n<!-- /gentle-ai:agent-routing -->\n\n" + middle + "\n\n" + bottom + "\n"
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}

	claudeModeSync(t)
	first := claudeMD(t, home)
	for _, line := range []string{top, middle, bottom} {
		if !strings.Contains(first, line) {
			t.Fatalf("user line %q was lost:\n%s", line, first)
		}
	}
	if strings.Contains(first, "COORDINATOR in full delegation") {
		t.Fatal("legacy full delegation text must be dropped")
	}
	if n := strings.Count(first, "<!-- gentle-ai:agent-routing -->"); n != 0 {
		t.Fatalf("agent-routing marker count = %d, want 0", n)
	}

	claudeModeSync(t)
	if second := claudeMD(t, home); second != first {
		t.Fatalf("second sync changed CLAUDE.md:\n--- first ---\n%s\n--- second ---\n%s", first, second)
	}
}

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
