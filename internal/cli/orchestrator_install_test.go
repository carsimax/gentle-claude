package cli

import (
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/catalog"
	"github.com/carsimax/gentle-claude/v5/internal/components/agentguidance"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

const (
	orchestratorOpenMarker       = "<!-- gentle-ai:orchestrator -->"
	legacyOrchestratorOpenMarker = "<!-- gentle-ai:sdd-orchestrator -->"
)

// orchestratorRuntimesForInstall lists every runtime whose installed prompt
// carries the minimal working guidance.
func orchestratorRuntimesForInstall(t *testing.T) []model.AgentID {
	t.Helper()

	var selected []model.AgentID
	for _, agent := range catalog.AllAgents() {
		if agent.ID != model.AgentClaudeCode {
			continue
		}
		adapter, err := agents.NewAdapter(agent.ID)
		if err != nil {
			t.Fatalf("NewAdapter(%q) error = %v", agent.ID, err)
		}
		if adapter.SupportsSystemPrompt() {
			selected = append(selected, agent.ID)
		}
	}
	return selected
}

// installedGuidance returns the path the agent loads guidance from and the
// decoded guidance text inside it.
func installedGuidance(t *testing.T, home string, agent model.AgentID) (string, string) {
	t.Helper()

	adapter, err := agents.NewAdapter(agent)
	if err != nil {
		t.Fatalf("NewAdapter(%q) error = %v", agent, err)
	}
	options, err := scopedRoutingGuidanceOptions(home, "", ScopeGlobal, adapter)
	if err != nil {
		t.Fatalf("scopedRoutingGuidanceOptions(%q) error = %v", agent, err)
	}
	paths, err := agentguidance.RoutingPathsWithOptions(home, agent, options)
	if err != nil || len(paths) == 0 {
		t.Fatalf("RoutingPathsWithOptions(%q) = %v, %v", agent, paths, err)
	}
	return paths[0], readTextFile(t, paths[0])
}

func TestInstallAndSyncDeliverOrchestratorOnceForEveryRuntime(t *testing.T) {
	for _, agent := range orchestratorRuntimesForInstall(t) {
		t.Run(string(agent), func(t *testing.T) {
			home := t.TempDir()
			selection := model.Selection{
				Agents:     []model.AgentID{agent},
				Components: []model.ComponentID{model.ComponentPersona},
				Persona:    model.PersonaGentleman,
			}

			runInstallInjectionSteps(t, newTestInstallRuntime(t, home, selection))
			path, prompt := installedGuidance(t, home, agent)
			installed := readTextFile(t, path)

			rendered, err := agentguidance.RenderOrchestrator(agent)
			if err != nil {
				t.Fatalf("RenderOrchestrator(%q) error = %v", agent, err)
			}
			if got := strings.Count(prompt, strings.TrimSpace(rendered)); got != 1 {
				t.Fatalf("installed prompt carries the minimal block %d times, want 1:\n%s", got, prompt)
			}
			if got := strings.Count(prompt, orchestratorOpenMarker); got != 1 {
				t.Fatalf("orchestrator marker count = %d, want 1", got)
			}
			if strings.Contains(prompt, routingOpenMarker) || strings.Contains(prompt, "<!-- gentle-ai:remote-authorization -->") {
				t.Fatal("installed prompt carries the retired routing or remote-authorization block")
			}
			if strings.Contains(prompt, legacyOrchestratorOpenMarker) {
				t.Fatal("install wrote the retired sdd-orchestrator marker")
			}
			for _, retired := range []string{"ODD protocol", "Delegation Triggers", "Task Size"} {
				if strings.Contains(prompt, retired) {
					t.Errorf("installed prompt still carries %q", retired)
				}
			}
			for _, pointer := range []string{"`odd-workflow` skill", "`rdd-review` skill"} {
				if !strings.Contains(prompt, pointer) {
					t.Errorf("installed prompt lacks the pointer %q", pointer)
				}
			}

			runInstallInjectionSteps(t, newTestInstallRuntime(t, home, selection))
			if got := readTextFile(t, path); got != installed {
				t.Fatalf("second install changed %s:\n%s", path, got)
			}
			runSyncInjectionSteps(t, home, selection)
			if got := readTextFile(t, path); got != installed {
				t.Fatalf("sync after install changed %s:\n%s", path, got)
			}
			runSyncInjectionSteps(t, home, selection)
			if got := readTextFile(t, path); got != installed {
				t.Fatalf("second sync changed %s:\n%s", path, got)
			}
		})
	}
}

// A v3.7.0 CLAUDE.md carried the orchestrator under the retired SDD marker.
// Upgrading must leave exactly one orchestrator block and every user byte.
func TestInstallUpgradesV370OrchestratorBlockAndKeepsUserText(t *testing.T) {
	for _, run := range []struct {
		name  string
		apply func(t *testing.T, home string, selection model.Selection)
	}{
		{"install", func(t *testing.T, home string, selection model.Selection) {
			runInstallInjectionSteps(t, newTestInstallRuntime(t, home, selection))
		}},
		{"sync", func(t *testing.T, home string, selection model.Selection) {
			runSyncInjectionSteps(t, home, selection)
		}},
	} {
		t.Run(run.name, func(t *testing.T) {
			home := t.TempDir()
			promptPath := systemPromptFileFor(t, home, model.AgentClaudeCode)
			legacy := "# My own rules\n\nAlways answer briefly.\n\n" +
				legacyOrchestratorOpenMarker + "\n# Agent Teams Lite — Orchestrator Instructions\n\n### SDD Workflow\n\nArtifact Store Mode\n<!-- /gentle-ai:sdd-orchestrator -->\n\n" +
				"<!-- gentle-ai:agent-routing -->\nstale routing\n<!-- /gentle-ai:agent-routing -->\n\n" +
				"User footer.\n"
			mustWriteFile(t, promptPath, []byte(legacy))
			selection := model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}}

			run.apply(t, home, selection)
			got := readTextFile(t, promptPath)

			if !strings.HasPrefix(got, "# My own rules\n\nAlways answer briefly.\n\n") || !strings.HasSuffix(got, "User footer.\n") {
				t.Fatalf("upgrade lost user text:\n%s", got)
			}
			if strings.Contains(got, legacyOrchestratorOpenMarker) || strings.Contains(got, "SDD Workflow") || strings.Contains(got, "Artifact Store Mode") {
				t.Fatalf("legacy SDD orchestrator survived the upgrade:\n%s", got)
			}
			if count := strings.Count(got, orchestratorOpenMarker); count != 1 {
				t.Fatalf("orchestrator block count = %d, want 1:\n%s", count, got)
			}
			if strings.Contains(got, routingOpenMarker) || strings.Contains(got, "stale routing") {
				t.Fatalf("stale routing block survived the upgrade:\n%s", got)
			}
			if !strings.Contains(got, "`odd-workflow` skill") {
				t.Errorf("upgraded prompt is missing the minimal block:\n%s", got)
			}

			run.apply(t, home, selection)
			if again := readTextFile(t, promptPath); again != got {
				t.Fatalf("second %s after upgrade changed the prompt:\n%s", run.name, again)
			}
		})
	}
}
