package cli

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/state"
)

const fullDelegationHeading = "### Orchestrator workflow mode: full delegation"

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

func captureOrchestratorModeNotice(t *testing.T) *strings.Builder {
	t.Helper()
	var buf strings.Builder
	previous := orchestratorModeNoticeWriter
	orchestratorModeNoticeWriter = &buf
	t.Cleanup(func() { orchestratorModeNoticeWriter = previous })
	return &buf
}

const orchestratorModeDeprecation = "--orchestrator-mode is deprecated and ignored: organic is the only orchestrator workflow\n"

func TestOrchestratorModeFlagIsDeprecatedNoOp(t *testing.T) {
	for _, value := range []string{"organic", "full-delegation"} {
		t.Run(value, func(t *testing.T) {
			home := stubClaudeModeHome(t)
			notice := captureOrchestratorModeNotice(t)

			claudeModeInstall(t, "--orchestrator-mode", value)
			if got := notice.String(); got != orchestratorModeDeprecation {
				t.Fatalf("install stderr = %q, want %q", got, orchestratorModeDeprecation)
			}
			if strings.Contains(claudeMD(t, home), fullDelegationHeading) {
				t.Fatal("install must not write the full delegation section")
			}
			if strings.Contains(stateText(t, home), "claude_orchestrator_mode") {
				t.Fatalf("state must not record the mode:\n%s", stateText(t, home))
			}

			notice.Reset()
			claudeModeSync(t, "--orchestrator-mode", value)
			if got := notice.String(); got != orchestratorModeDeprecation {
				t.Fatalf("sync stderr = %q, want %q", got, orchestratorModeDeprecation)
			}
			if strings.Contains(claudeMD(t, home), fullDelegationHeading) {
				t.Fatal("sync must not write the full delegation section")
			}
			if strings.Contains(stateText(t, home), "claude_orchestrator_mode") {
				t.Fatal("sync must not record the mode")
			}
		})
	}
}

func TestOrchestratorModeFlagRejectsInvalidValues(t *testing.T) {
	for _, v := range []string{"bogus", "", "FULL-DELEGATION", "full_delegation"} {
		want := `invalid Claude orchestrator mode "` + v + `" (valid values: organic, full-delegation); the flag is deprecated and ignored, so omit it or run ` + "`gentle-claude help`" + ` for the supported flags`
		notice := captureOrchestratorModeNotice(t)
		if _, err := ParseSyncFlags([]string{"--orchestrator-mode", v}); err == nil || err.Error() != want {
			t.Fatalf("sync %q: err=%v want %q", v, err, want)
		}
		if _, err := ParseInstallFlags([]string{"--orchestrator-mode", v}); err == nil || err.Error() != want {
			t.Fatalf("install %q: err=%v want %q", v, err, want)
		}
		if notice.Len() != 0 {
			t.Fatalf("invalid value must not warn, got %q", notice.String())
		}
	}
}

func TestOrchestratorModeHelpMarksFlagDeprecated(t *testing.T) {
	var install, sync strings.Builder
	PrintInstallHelp(&install)
	PrintSyncHelp(&sync)
	for name, help := range map[string]string{"install": install.String(), "sync": sync.String()} {
		if !strings.Contains(help, "--orchestrator-mode organic|full-delegation") || !strings.Contains(help, "Deprecated") {
			t.Fatalf("%s help must document the deprecated flag:\n%s", name, help)
		}
		if strings.Contains(help, "routes every authorized change") {
			t.Fatalf("%s help still describes full delegation:\n%s", name, help)
		}
	}
}

func TestInstallAndSyncWithoutOrchestratorModeStayOrganic(t *testing.T) {
	home := stubClaudeModeHome(t)
	notice := captureOrchestratorModeNotice(t)

	claudeModeInstall(t)
	claudeModeSync(t)
	if notice.Len() != 0 {
		t.Fatalf("no flag must not warn, got %q", notice.String())
	}
	if strings.Contains(claudeMD(t, home), fullDelegationHeading) {
		t.Fatal("default install and sync must stay organic")
	}
	if strings.Contains(stateText(t, home), "claude_orchestrator_mode") {
		t.Fatal("state must not mention the mode")
	}
}

func TestSyncRewritesLegacyFullDelegationSectionAndLegacyState(t *testing.T) {
	home := stubClaudeModeHome(t)
	claudeModeInstall(t)
	organic := claudeMD(t, home)

	// A pre-removal install: the managed routing section ends with the old
	// full delegation text and state.json carries the saved mode.
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	legacy := strings.Replace(organic, "<!-- /gentle-ai:agent-routing -->", "\n\n"+fullDelegationHeading+"\n\nYou are a COORDINATOR in full delegation mode: you never implement.\n<!-- /gentle-ai:agent-routing -->", 1)
	if legacy == organic {
		t.Fatal("fixture marker not found in CLAUDE.md")
	}
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	raw := stateText(t, home)
	legacyState := strings.Replace(raw, "{", "{\n  \"claude_orchestrator_mode\": \"full-delegation\",", 1)
	if err := os.WriteFile(state.Path(home), []byte(legacyState), 0o644); err != nil {
		t.Fatal(err)
	}

	claudeModeSync(t)

	got := claudeMD(t, home)
	if strings.Contains(strings.ToLower(got), "full delegation") || strings.Contains(got, "COORDINATOR") {
		t.Fatal("sync must drop the stale full delegation section")
	}
	if got != organic {
		t.Fatal("sync must restore the organic render byte for byte")
	}
	if strings.Count(got, "<!-- gentle-ai:agent-routing -->") != 1 {
		t.Fatal("routing section must not be duplicated")
	}
	if strings.Contains(stateText(t, home), "claude_orchestrator_mode") {
		t.Fatalf("the next state write must drop the legacy key:\n%s", stateText(t, home))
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
	closing := "<!-- /gentle-ai:agent-routing -->"
	legacy := strings.Replace(organic, closing, "\n\n"+fullDelegationHeading+"\n\nYou are a COORDINATOR in full delegation mode: you never implement.\n"+closing+"\n\n"+middle+"\n", 1)
	if legacy == organic {
		t.Fatal("fixture marker not found in CLAUDE.md")
	}
	legacy = top + "\n\n" + legacy + "\n" + bottom + "\n"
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
	if n := strings.Count(first, "<!-- gentle-ai:agent-routing -->"); n != 1 {
		t.Fatalf("agent-routing marker count = %d, want 1", n)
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

func TestOrchestratorModeInvalidValueDoesNotMutateAndRepeatWarnsOnce(t *testing.T) {
	home := stubClaudeModeHome(t)
	claudeModeInstall(t)
	statePath := state.Path(home)
	mdPath := filepath.Join(home, ".claude", "CLAUDE.md")
	stateBefore, mdBefore := fileSHA256(t, statePath), fileSHA256(t, mdPath)

	if _, err := RunSync([]string{"--agent", "claude-code", "--scope", "global", "--orchestrator-mode", "bogus"}); err == nil {
		t.Fatal("sync with an invalid --orchestrator-mode must fail")
	}
	if got := fileSHA256(t, statePath); got != stateBefore {
		t.Fatal("state.json changed after a rejected sync")
	}
	if got := fileSHA256(t, mdPath); got != mdBefore {
		t.Fatal("CLAUDE.md changed after a rejected sync")
	}

	notice := captureOrchestratorModeNotice(t)
	if _, err := ParseSyncFlags([]string{"--orchestrator-mode", "organic", "--orchestrator-mode", "full-delegation"}); err != nil {
		t.Fatalf("ParseSyncFlags error = %v", err)
	}
	if got := notice.String(); got != orchestratorModeDeprecation {
		t.Fatalf("repeated flag stderr = %q, want exactly one %q", got, orchestratorModeDeprecation)
	}
}
