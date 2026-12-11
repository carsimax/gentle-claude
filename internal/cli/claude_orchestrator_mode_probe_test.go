package cli

import (
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
	"github.com/carsimax/gentle-claude/v5/internal/state"
)

func TestOrchestratorModeRejectsInvalidValuesOnSyncAndInstall(t *testing.T) {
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
