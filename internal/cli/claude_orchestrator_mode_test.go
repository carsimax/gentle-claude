package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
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
	if _, err := ParseSyncFlags([]string{"--orchestrator-mode", "bogus"}); err == nil || !strings.Contains(err.Error(), "organic") || !strings.Contains(err.Error(), "full-delegation") {
		t.Fatalf("sync invalid value error = %v", err)
	}
	if _, err := ParseInstallFlags([]string{"--orchestrator-mode", "bogus"}); err == nil || !strings.Contains(err.Error(), "organic") || !strings.Contains(err.Error(), "full-delegation") {
		t.Fatalf("install invalid value error = %v", err)
	}
}

func TestOrchestratorModeInstallSyncLifecycle(t *testing.T) {
	home := stubClaudeModeHome(t)

	claudeModeInstall(t)
	organic := claudeMD(t, home)
	if strings.Contains(organic, fullDelegationHeading) {
		t.Fatal("default install must not carry the full delegation section")
	}
	if got := persistedClaudeMode(t, home); got != "" {
		t.Fatalf("organic default must not be persisted, got %q", got)
	}
	raw, err := os.ReadFile(state.Path(home))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "claude_orchestrator_mode") {
		t.Fatalf("state must not mention the mode when organic:\n%s", raw)
	}

	claudeModeInstall(t, "--orchestrator-mode", "full-delegation")
	full := claudeMD(t, home)
	if !strings.Contains(full, fullDelegationHeading) || !strings.Contains(full, "never edit a file yourself") {
		t.Fatal("install --orchestrator-mode full-delegation must write the section")
	}
	if got := persistedClaudeMode(t, home); got != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("persisted mode = %q", got)
	}

	claudeModeSync(t)
	if !strings.Contains(claudeMD(t, home), fullDelegationHeading) || persistedClaudeMode(t, home) != model.ClaudeOrchestratorFullDelegation {
		t.Fatal("sync without the flag must keep the persisted mode")
	}

	claudeModeSync(t, "--orchestrator-mode", "organic")
	if got := claudeMD(t, home); strings.Contains(got, fullDelegationHeading) {
		t.Fatal("sync --orchestrator-mode organic must remove the section")
	} else if got != organic {
		t.Fatal("organic output after switching back must be byte-identical to the no-flag render")
	}
	if got := persistedClaudeMode(t, home); got != "" {
		t.Fatalf("organic must clear the persisted mode, got %q", got)
	}

	claudeModeSync(t, "--orchestrator-mode", "full-delegation")
	if !strings.Contains(claudeMD(t, home), fullDelegationHeading) || persistedClaudeMode(t, home) != model.ClaudeOrchestratorFullDelegation {
		t.Fatal("sync --orchestrator-mode full-delegation must write and persist the mode")
	}
}

func TestOrchestratorModeSyncRejectsInvalidValueWithoutWriting(t *testing.T) {
	home := stubClaudeModeHome(t)
	claudeModeInstall(t)
	before := claudeMD(t, home)
	if _, err := RunSync([]string{"--agent", "claude-code", "--orchestrator-mode", "bogus"}); err == nil || !strings.Contains(err.Error(), "organic") {
		t.Fatalf("RunSync error = %v", err)
	}
	if claudeMD(t, home) != before || persistedClaudeMode(t, home) != "" {
		t.Fatal("rejected value must leave files and state unchanged")
	}
}
