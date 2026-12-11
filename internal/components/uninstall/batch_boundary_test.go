package uninstall

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/state"
)

// TestExecutePlanReportsPerAgentOutcomesInsteadOfAbortingOnTheFirstFailure
// pins the boundary itself: a failing operation must not stop the operations
// that belong to other agents, and only agents with no failed operation may
// commit their state removal.
func TestExecutePlanReportsPerAgentOutcomesInsteadOfAbortingOnTheFirstFailure(t *testing.T) {
	home := t.TempDir()
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{"claude-code", "other-agent", "failing-agent"}}); err != nil {
		t.Fatal(err)
	}
	svc, err := NewService(home, t.TempDir(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	svc.snapshotter = stubSnapshotter{}

	failure := errors.New("clean json file: invalid character 'p'")
	ranAfterFailure := false
	plan := plan{operations: []operation{
		{typeID: opRewriteFile, path: filepath.Join(home, "a-fails"), agents: []model.AgentID{agentFailing}, apply: func(string) (bool, bool, error) {
			return false, false, failure
		}},
		{typeID: opRewriteFile, path: filepath.Join(home, "b-succeeds"), agents: []model.AgentID{model.AgentClaudeCode}, apply: func(string) (bool, bool, error) {
			ranAfterFailure = true
			return true, false, nil
		}},
	}}

	result, err := svc.executePlan(plan, []model.AgentID{model.AgentClaudeCode, agentOther, agentFailing})
	if err == nil {
		t.Fatal("executePlan() error = nil, want the failure surfaced")
	}
	if !errors.Is(err, failure) {
		t.Fatalf("executePlan() error = %v, want it to wrap the operation failure", err)
	}
	if !ranAfterFailure {
		t.Fatal("operations after the failing one did not run: the batch still aborts on first failure")
	}
	if !slices.Equal(result.FailedAgents, []model.AgentID{agentFailing}) {
		t.Fatalf("FailedAgents = %v, want [failing-agent]", result.FailedAgents)
	}
	if !slices.Equal(result.AgentsRemovedFromState, []model.AgentID{model.AgentClaudeCode, agentOther}) {
		t.Fatalf("AgentsRemovedFromState = %v, want the two agents with no failed operation", result.AgentsRemovedFromState)
	}
	if !slices.Contains(result.ChangedFiles, filepath.Join(home, "b-succeeds")) {
		t.Fatalf("ChangedFiles = %v, want the operation that ran after the failure", result.ChangedFiles)
	}

	current, err := state.Read(home)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(current.InstalledAgents, []string{"failing-agent"}) {
		t.Fatalf("state.json installed_agents = %v, want only the failed agent retained", current.InstalledAgents)
	}
}

// TestExecutePlanWithholdsEveryAgentWhenAnUnattributedOperationFails keeps the
// commit boundary conservative: an operation nobody owns cannot be blamed on
// one agent, so no agent may claim a clean uninstall.
func TestExecutePlanWithholdsEveryAgentWhenAnUnattributedOperationFails(t *testing.T) {
	home := t.TempDir()
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{"claude-code", "other-agent"}}); err != nil {
		t.Fatal(err)
	}
	svc, err := NewService(home, t.TempDir(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	svc.snapshotter = stubSnapshotter{}

	plan := plan{operations: []operation{
		{typeID: opRemoveFile, path: filepath.Join(home, "shared"), apply: func(string) (bool, bool, error) {
			return false, false, errors.New("permission denied")
		}},
	}}

	result, err := svc.executePlan(plan, []model.AgentID{model.AgentClaudeCode, agentOther})
	if err == nil {
		t.Fatal("executePlan() error = nil, want the failure surfaced")
	}
	if len(result.AgentsRemovedFromState) != 0 {
		t.Fatalf("AgentsRemovedFromState = %v, want none", result.AgentsRemovedFromState)
	}
	if !slices.Equal(result.FailedAgents, []model.AgentID{model.AgentClaudeCode, agentOther}) {
		t.Fatalf("FailedAgents = %v, want every agent in the batch", result.FailedAgents)
	}

	current, err := state.Read(home)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(current.InstalledAgents, []string{"claude-code", "other-agent"}) {
		t.Fatalf("state.json installed_agents = %v, want untouched", current.InstalledAgents)
	}
}

// TestBuildPlanAttributesOperationsToTheAgentsThatContributedThem is what makes
// the commit boundary meaningful: without attribution every failure blocks the
// whole batch.
func TestBuildPlanAttributesOperationsToTheAgentsThatContributedThem(t *testing.T) {
	home := t.TempDir()
	svc, err := NewService(home, t.TempDir(), "dev")
	if err != nil {
		t.Fatal(err)
	}

	built, err := svc.buildPlan([]model.AgentID{model.AgentClaudeCode}, []model.ComponentID{model.ComponentTheme, model.ComponentPersona})
	if err != nil {
		t.Fatal(err)
	}
	if len(built.operations) == 0 {
		t.Fatal("buildPlan() produced no operations")
	}
	for _, op := range built.operations {
		if len(op.agents) == 0 {
			t.Fatalf("operation %q has no agent attribution", op.path)
		}
	}

	claudeSettings := filepath.Join(home, ".claude", "settings.json")
	assertOperationAgents(t, built, claudeSettings, []model.AgentID{model.AgentClaudeCode})
}

var (
	agentFailing = model.AgentID("failing-agent")
	agentOther   = model.AgentID("other-agent")
)

func assertOperationAgents(t *testing.T, built plan, path string, want []model.AgentID) {
	t.Helper()
	for _, op := range built.operations {
		if op.path != path {
			continue
		}
		if !slices.Equal(op.agents, want) {
			t.Fatalf("operation %q agents = %v, want %v", path, op.agents, want)
		}
		return
	}
	t.Fatalf("buildPlan() has no operation for %q", path)
}

func writeBatchFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
