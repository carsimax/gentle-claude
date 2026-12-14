package state

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func TestRecordClaudeOrchestratorModeOrganicClearsAndEmptyKeeps(t *testing.T) {
	s := InstallState{}
	s.RecordClaudeOrchestratorMode(model.ClaudeOrchestratorFullDelegation)
	s.RecordClaudeOrchestratorMode("")
	if s.ClaudeOrchestratorMode != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("empty must keep, got %q", s.ClaudeOrchestratorMode)
	}
	if got := MergeAgents(s, []string{"cursor"}).ClaudeOrchestratorMode; got != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("MergeAgents dropped mode: %q", got)
	}
	s.RecordClaudeOrchestratorMode(model.ClaudeOrchestratorOrganic)
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "claude_orchestrator_mode") {
		t.Fatalf("organic must not serialize: %s", b)
	}
}
