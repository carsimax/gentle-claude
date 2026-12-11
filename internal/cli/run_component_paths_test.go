package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/agents"
	opencodeagent "github.com/gentleman-programming/gentle-ai/v5/internal/agents/opencode"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/agentguidance"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/opencodedefault"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/telemetryruntime"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/pipeline"
	"github.com/gentleman-programming/gentle-ai/v5/internal/planner"
	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
)

type failingPostApplyRollbackStep struct{ err error }

func (s failingPostApplyRollbackStep) ID() string      { return "failing-post-apply-rollback" }
func (s failingPostApplyRollbackStep) Run() error      { return nil }
func (s failingPostApplyRollbackStep) Rollback() error { return s.err }

func TestNativeReviewPostApplyErrorJoinsRollbackFailure(t *testing.T) {
	cause, rollbackFailure := errors.New("post-apply error"), errors.New("rollback error")
	orchestrator := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy())
	execution := orchestrator.Execute(pipeline.StagePlan{Apply: []pipeline.Step{failingPostApplyRollbackStep{err: rollbackFailure}}})
	if execution.Err != nil {
		t.Fatal(execution.Err)
	}
	err := rollbackPostApplyError(orchestrator, execution, cause)
	if !errors.Is(err, cause) || !errors.Is(err, rollbackFailure) {
		t.Fatalf("joined error = %v", err)
	}
}

func TestNativeReviewPreservedAction(t *testing.T) {
	// Recovery examples must use supported parser syntax, with scope explicit.
	for _, runtime := range []string{"claude-code", "kiro-ide", "kimi"} {
		for _, scope := range []string{"global", "workspace"} {
			t.Run(runtime+"/"+scope, func(t *testing.T) {
				flags, err := ParseSyncFlags([]string{"--agent", runtime, "--scope", scope})
				if err != nil {
					t.Fatal(err)
				}
				ids, err := asAgentIDs(flags.Agents)
				if err != nil || len(ids) != 1 || string(ids[0]) != runtime {
					t.Fatalf("recovery runtime = %v, %v", ids, err)
				}
				resolved, err := ResolveInstallScope(flags.Scope)
				if err != nil || string(resolved) != scope {
					t.Fatalf("recovery scope = %v, %v", resolved, err)
				}
			})
		}
	}
	for _, path := range []string{
		"/fixture/.kiro/agents/jd-judge-a.md",
		"/fixture with spaces/.claude/agents/jd-judge-a.md",
		`C:\fixture with spaces\agents\jd-judge-a.md`,
	} {
		t.Run(path, func(t *testing.T) {
			got := nativeReviewPreservedAction(path)
			for _, want := range []string{
				"Native review agent " + path + " was preserved, not updated",
				"ownership cannot be verified",
				"missing ledger entry or differing recorded hash",
				"does not mean you customized the file",
				"Keeping it unchanged is valid",
				"back up this file and verify the backup",
				"remove only this warned file",
				"rerun your existing gentle-ai install or gentle-ai sync command",
				"same runtime, scope, and model choices",
				"Gentle AI will not adopt or delete it automatically",
			} {
				if !strings.Contains(got, want) {
					t.Errorf("action missing %q: %s", want, got)
				}
			}
			for _, unwanted := range []string{"unknown or modified", "merge changes into your copy"} {
				if strings.Contains(got, unwanted) {
					t.Errorf("action contains misleading advice %q: %s", unwanted, got)
				}
			}
		})
	}
}

func TestComponentPathsSDDIncludesSystemPromptForPromptFileAdapters(t *testing.T) {
	home := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{
		model.AgentClaudeCode,
		model.AgentGeminiCLI,
		model.AgentCursor,
		model.AgentVSCodeCopilot,
	})

	paths := componentPathsWithWorkspaceScoped(home, "", ScopeGlobal, model.Selection{}, adapters, model.ComponentSDD)

	for _, adapter := range adapters {
		p := adapter.SystemPromptFile(home)
		if !containsPath(paths, p) {
			t.Fatalf("componentPaths(sdd) missing system prompt path %q\npaths=%v", p, paths)
		}
	}
}

func TestComponentPathsLegacyCommandsExactAndAbsentFromODD(t *testing.T) {
	home := t.TempDir()
	for _, tc := range []struct {
		agent  model.AgentID
		dir    string
		prefix string
	}{
		{model.AgentClaudeCode, ".claude/commands", "gentle-"},
		{model.AgentOpenCode, ".config/opencode/commands", ""},
	} {
		adapter := resolveAdapters([]model.AgentID{tc.agent})[0]
		paths := componentPathsWithWorkspaceScoped(home, "", ScopeGlobal, model.Selection{}, []agents.Adapter{adapter}, model.ComponentSDD)
		names := []string{"sdd-init", "sdd-new", "sdd-continue", "sdd-status", "sdd-explore", "sdd-research", "sdd-ff", "sdd-apply", "sdd-verify", "sdd-archive", "sdd-onboard"}
		for _, name := range names {
			for _, prefix := range []string{tc.prefix, ""} {
				path := filepath.Join(home, tc.dir, prefix+name+".md")
				if !containsPath(paths, path) {
					t.Errorf("legacy inventory missing %s", path)
				}
			}
		}
		active := componentPathsWithWorkspaceScoped(home, "", ScopeGlobal, model.Selection{}, []agents.Adapter{adapter}, model.ComponentPersona)
		for _, path := range active {
			if strings.Contains(path, "/commands/sdd-") || strings.Contains(path, "/commands/gentle-sdd-") {
				t.Errorf("active ODD inventory includes legacy command %s", path)
			}
		}
	}
}

func TestComponentPathsClaudeRetainsReviewAndRouting(t *testing.T) {
	home := t.TempDir()
	selection := model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}}
	targets, err := backupTargets(home, "", ScopeGlobal, selection, planner.ResolvedPlan{Agents: selection.Agents})
	if err != nil {
		t.Fatal(err)
	}
	for _, relative := range []string{".claude/CLAUDE.md", ".claude/agents/review-risk.md", ".claude/agents/jd-judge-a.md"} {
		if !containsPath(targets, filepath.Join(home, relative)) {
			t.Errorf("retained Claude path missing: %s", relative)
		}
	}
}

func assertRetainedOpenCodePluginPaths(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	selection := model.Selection{Agents: []model.AgentID{model.AgentOpenCode}}
	targets, err := backupTargets(home, "", ScopeGlobal, selection, planner.ResolvedPlan{Agents: selection.Agents})
	if err != nil {
		t.Fatal(err)
	}
	for _, plugin := range []string{"model-variants.ts", "opencode-review-transport.ts", "skill-registry.ts", "telemetry-runtime.ts"} {
		want := filepath.Join(home, ".config", "opencode", "plugins", plugin)
		if !containsPath(targets, want) {
			t.Errorf("ODD install snapshot missing retained plugin %s", want)
		}
	}
	// Install removes retired plugins whose bytes a release shipped, so the
	// snapshot must cover them for rollback.
	for _, plugin := range []string{"background-agents.ts", "review-result-artifacts.ts", "sdd-task-result-artifacts.ts"} {
		want := filepath.Join(home, ".config", "opencode", "plugins", plugin)
		if !containsPath(targets, want) {
			t.Errorf("install snapshot missing retired plugin %s", want)
		}
	}
}

func TestComponentPathsWorkspaceScopedOpenCodeSDDUsesWorkspaceManagedPaths(t *testing.T) {
	home, workspace := t.TempDir(), t.TempDir()
	selection := model.Selection{Agents: []model.AgentID{model.AgentOpenCode}, Skills: []model.SkillID{model.SkillGoTesting}}
	selection.Components = []model.ComponentID{model.ComponentSkills}
	paths := componentPathsWithWorkspaceScoped(home, workspace, ScopeWorkspace, selection, resolveAdapters(selection.Agents), model.ComponentSkills)
	want := filepath.Join(workspace, ".config", "opencode", "skills", "go-testing", "SKILL.md")
	if !containsPath(paths, want) {
		t.Fatalf("workspace skill missing: %v", paths)
	}
	if containsPath(paths, filepath.Join(home, ".config", "opencode", "skills", "go-testing", "SKILL.md")) {
		t.Fatalf("home skill leaked: %v", paths)
	}
}

func TestComponentPathsSDDIncludesSkillsAndSharedConventions(t *testing.T) {
	home := t.TempDir()
	selection := model.Selection{Skills: []model.SkillID{model.SkillGoTesting, model.SkillJudgmentDay}}
	paths := componentPathsWithWorkspaceScoped(home, "", ScopeGlobal, selection, resolveAdapters([]model.AgentID{model.AgentGeminiCLI}), model.ComponentSkills)
	for _, skill := range []string{"go-testing", "judgment-day"} {
		want := filepath.Join(home, ".gemini", "skills", skill, "SKILL.md")
		if !containsPath(paths, want) {
			t.Errorf("retained skill missing: %s", want)
		}
	}
}

func TestComponentPathsWithWorkspaceOpenClawSDDUsesWorkspaceScopedSkills(t *testing.T) {
	home, workspace := t.TempDir(), t.TempDir()
	selection := model.Selection{Skills: []model.SkillID{model.SkillGoTesting}}
	adapters := resolveAdapters([]model.AgentID{model.AgentOpenClaw})
	paths := componentPathsWithWorkspaceScoped(home, workspace, ScopeWorkspace, selection, adapters, model.ComponentSkills)
	want := filepath.Join(workspace, ".openclaw", "skills", "go-testing", "SKILL.md")
	if !containsPath(paths, want) {
		t.Fatalf("workspace skill missing: %v", paths)
	}
	if containsPath(paths, filepath.Join(home, ".openclaw", "skills", "go-testing", "SKILL.md")) {
		t.Fatalf("home skill leaked: %v", paths)
	}
}

func TestComponentPathsOpenClawSkillsSkipsSDDPhaseSkills(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{model.AgentOpenClaw})
	selection := model.Selection{
		Skills: []model.SkillID{
			model.SkillSDDInit,
			model.SkillGoTesting,
			model.SkillSDDOnboard,
		},
	}

	paths := componentPathsWithWorkspaceScoped(home, workspace, ScopeWorkspace, selection, adapters, model.ComponentSkills)

	want := filepath.Join(workspace, ".openclaw", "skills", "go-testing", "SKILL.md")
	if !containsPath(paths, want) {
		t.Fatalf("componentPaths(skills,openclaw) missing portable skill path %q\npaths=%v", want, paths)
	}

	for _, unwanted := range []string{
		filepath.Join(workspace, ".openclaw", "skills", "sdd-init", "SKILL.md"),
		filepath.Join(workspace, ".openclaw", "skills", "sdd-onboard", "SKILL.md"),
	} {
		if containsPath(paths, unwanted) {
			t.Fatalf("componentPaths(skills,openclaw) must not verify SDD phase skill path %q\npaths=%v", unwanted, paths)
		}
	}
}

func TestComponentPathsWorkspaceScopedSkillsUsesWorkspaceDir(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{model.AgentClaudeCode})
	selection := model.Selection{
		Skills: []model.SkillID{
			model.SkillGoTesting,
			model.SkillBranchPR,
		},
	}

	paths := componentPathsWithWorkspaceScoped(home, workspace, ScopeWorkspace, selection, adapters, model.ComponentSkills)

	for _, want := range []string{
		filepath.Join(workspace, ".claude", "skills", "go-testing", "SKILL.md"),
		filepath.Join(workspace, ".claude", "skills", "branch-pr", "SKILL.md"),
	} {
		if !containsPath(paths, want) {
			t.Fatalf("componentPathsWithWorkspaceScoped(skills,claude-code,workspace) missing workspace-scoped path %q\npaths=%v", want, paths)
		}
	}

	for _, unwanted := range []string{
		filepath.Join(home, ".claude", "skills", "go-testing", "SKILL.md"),
		filepath.Join(home, ".claude", "skills", "branch-pr", "SKILL.md"),
	} {
		if containsPath(paths, unwanted) {
			t.Fatalf("componentPathsWithWorkspaceScoped(skills,claude-code,workspace) must not include home-scoped path %q\npaths=%v", unwanted, paths)
		}
	}
}

// TestInstallWorkspaceScopeVerificationWithNoGlobalSkills verifies that
// post-apply verification succeeds when --scope=workspace is used and no
// global skill files exist. This is a regression test for issue #785:
// the verifier used to check home-scoped paths even when workspace scope
// was active, causing false failures when only workspace skills existed.
func TestInstallWorkspaceScopeVerificationWithNoGlobalSkills(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{model.AgentClaudeCode})
	selection := model.Selection{
		Skills: []model.SkillID{
			model.SkillGoTesting,
			model.SkillBranchPR,
		},
	}

	// Simulate workspace-scoped install: skills are written to workspace only.
	// The verification should check workspace paths, not home paths.
	paths := componentPathsWithWorkspaceScoped(home, workspace, ScopeWorkspace, selection, adapters, model.ComponentSkills)

	// Verify that workspace paths are included (these should exist after install).
	for _, want := range []string{
		filepath.Join(workspace, ".claude", "skills", "go-testing", "SKILL.md"),
		filepath.Join(workspace, ".claude", "skills", "branch-pr", "SKILL.md"),
	} {
		if !containsPath(paths, want) {
			t.Fatalf("workspace-scoped verification missing workspace path %q\npaths=%v", want, paths)
		}
	}

	// Verify that home paths are NOT included (these would cause false failures
	// if checked when only workspace skills exist).
	for _, unwanted := range []string{
		filepath.Join(home, ".claude", "skills", "go-testing", "SKILL.md"),
		filepath.Join(home, ".claude", "skills", "branch-pr", "SKILL.md"),
	} {
		if containsPath(paths, unwanted) {
			t.Fatalf("workspace-scoped verification must not check home path %q when scope=workspace\npaths=%v", unwanted, paths)
		}
	}
}

// TestComponentPathsContext7ClaudeUsesUserRegistry pins Claude Context7 to
// the file injection actually writes: ~/.claude.json (issue #1868).
// settings.json is only mutated best-effort and may not exist, and the legacy
// managed ~/.claude/mcp/context7.json is removed by injection, so verifying
// either would fail on a healthy install.
func TestComponentPathsContext7ClaudeUsesUserRegistry(t *testing.T) {
	home := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{model.AgentClaudeCode})

	paths := componentPathsWithWorkspaceScoped(home, "", ScopeGlobal, model.Selection{}, adapters, model.ComponentContext7)

	registry := filepath.Join(home, ".claude.json")
	if !containsPath(paths, registry) {
		t.Fatalf("componentPaths(context7,claude) missing %q\npaths=%v", registry, paths)
	}
	for _, absent := range []string{
		filepath.Join(home, ".claude", "mcp", "context7.json"),
		filepath.Join(home, ".claude", "settings.json"),
	} {
		if containsPath(paths, absent) {
			t.Fatalf("componentPaths(context7,claude) must not require %q\npaths=%v", absent, paths)
		}
	}
}

// TestComponentPathsContext7ClaudeRespectsWorkspaceScope pins workspace-scoped
// Claude Context7 to <workspace>/.mcp.json, the project-scoped file Claude Code
// loads MCP servers from (issue #2213). The inert settings.json merge is never
// written, so verifying it would fail on a healthy install.
func TestComponentPathsContext7ClaudeRespectsWorkspaceScope(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{model.AgentClaudeCode})

	paths := componentPathsWithWorkspaceScoped(home, workspace, ScopeWorkspace, model.Selection{}, adapters, model.ComponentContext7)

	want := filepath.Join(workspace, ".mcp.json")
	if !containsPath(paths, want) {
		t.Fatalf("componentPathsWithWorkspaceScoped(context7,claude) with ScopeWorkspace missing %q\npaths=%v", want, paths)
	}
	for _, absent := range []string{
		filepath.Join(workspace, ".claude", "settings.json"),
		filepath.Join(home, ".claude.json"),
	} {
		if containsPath(paths, absent) {
			t.Fatalf("componentPathsWithWorkspaceScoped(context7,claude) with ScopeWorkspace must not require %q\npaths=%v", absent, paths)
		}
	}
}

func TestComponentPathsEngramClaudeUsesUserRegistryAndPreservesWorkspaceScope(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{model.AgentClaudeCode})

	global := componentPathsWithWorkspaceScoped(home, "", ScopeGlobal, model.Selection{}, adapters, model.ComponentEngram)
	registry := filepath.Join(home, ".claude.json")
	legacy := filepath.Join(home, ".claude", "mcp", "engram.json")
	if !containsPath(global, registry) || containsPath(global, legacy) {
		t.Fatalf("global Engram paths must use only Claude's user registry; paths=%v", global)
	}

	workspacePaths := componentPathsWithWorkspaceScoped(home, workspace, ScopeWorkspace, model.Selection{}, adapters, model.ComponentEngram)
	workspaceLegacy := filepath.Join(workspace, ".claude", "mcp", "engram.json")
	if !containsPath(workspacePaths, workspaceLegacy) || containsPath(workspacePaths, filepath.Join(workspace, ".claude.json")) {
		t.Fatalf("workspace Engram paths must remain unchanged; paths=%v", workspacePaths)
	}
}

// TestComponentPathsPermissionsCodexContributesNoPaths pins that the
// Permission component claims nothing under ~/.codex. gentle-ai does not write
// Codex's permissions config — not a profile, and not the legacy cleanup that
// used to strip one — so there is no injection target to verify and nothing to
// snapshot for rollback. A path reappearing here would mean something started
// writing that file again (#1794).
func TestComponentPathsPermissionsCodexContributesNoPaths(t *testing.T) {
	home := t.TempDir()
	configPath := filepath.Join(home, ".codex", "config.toml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(configPath, []byte("model = \"gpt-5.5\"\n"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	adapters := resolveAdapters([]model.AgentID{model.AgentCodex})

	paths := componentPathsWithWorkspaceScoped(home, "", ScopeGlobal, model.Selection{}, adapters, model.ComponentPermission)

	if len(paths) != 0 {
		t.Fatalf("componentPaths(permissions,codex) = %v, want none", paths)
	}
}

func TestComponentPathsPermissionsSkipsAgentsWithoutInjectionTarget(t *testing.T) {
	home := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{
		model.AgentCursor,
		model.AgentAntigravity,
		model.AgentHermes,
	})

	paths := componentPathsWithWorkspaceScoped(home, "", ScopeGlobal, model.Selection{}, adapters, model.ComponentPermission)

	for _, adapter := range adapters {
		unwanted := adapter.SettingsPath(home)
		if unwanted == "" {
			continue
		}
		if containsPath(paths, unwanted) {
			t.Fatalf("componentPaths(permissions) must not include unsupported injection path %q\npaths=%v", unwanted, paths)
		}
	}
}

func containsPath(paths []string, want string) bool {
	for _, p := range paths {
		if p == want {
			return true
		}
	}
	return false
}

// ─── Organic routing guidance is installed for every configured agent ──────
//
// Routing guidance decides how an agent picks between direct, delegated, and
// proposed work. It is therefore unconditional: an install that did not select
// the optional SDD component must still receive it (issue #1794).

const (
	routingOpenMarker  = "<!-- gentle-ai:" + agentguidance.RoutingSectionID + " -->"
	routingCloseMarker = "<!-- /gentle-ai:" + agentguidance.RoutingSectionID + " -->"

	legacyTriggerRulesOpenMarker = "<!-- gentle-ai:trigger-rules -->"
)

// newTestInstallRuntime builds an install runtime whose resolved plan mirrors
// the selection, which is what the real planner produces for these inputs.
func newTestInstallRuntime(t *testing.T, home string, selection model.Selection) *installRuntime {
	t.Helper()

	resolved := planner.ResolvedPlan{Agents: selection.Agents, OrderedComponents: selection.Components}
	rt, err := newInstallRuntime(home, ScopeGlobal, ChannelStable, selection, resolved, system.PlatformProfile{PackageManager: "brew"})
	if err != nil {
		t.Fatalf("newInstallRuntime() error = %v", err)
	}
	return rt
}

// runInstallInjectionSteps executes the staged apply steps that write managed
// assets. Agent installation steps are skipped because they shell out to real
// package managers, which is unrelated to what these tests assert.
func runInstallInjectionSteps(t *testing.T, rt *installRuntime) {
	t.Helper()

	for _, step := range rt.stagePlan().Apply {
		if _, isAgentInstall := step.(noopStep); isAgentInstall {
			continue
		}
		if err := step.Run(); err != nil {
			t.Fatalf("Run(%s) error = %v", step.ID(), err)
		}
	}
}

// runInstallComponentSteps executes only the component steps, which is how a
// later run reaches an already-guided installation.
func runInstallComponentSteps(t *testing.T, rt *installRuntime) {
	t.Helper()

	for _, step := range rt.stagePlan().Apply {
		if _, isComponent := step.(componentApplyStep); !isComponent {
			continue
		}
		if err := step.Run(); err != nil {
			t.Fatalf("Run(%s) error = %v", step.ID(), err)
		}
	}
}

func systemPromptFileFor(t *testing.T, home string, agent model.AgentID) string {
	t.Helper()

	adapter, err := agents.NewAdapter(agent)
	if err != nil {
		t.Fatalf("NewAdapter(%q) error = %v", agent, err)
	}
	return adapter.SystemPromptFile(home)
}

func readTextFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	return string(content)
}

func openCodeSettingsPath(home string) string {
	return filepath.Join(home, ".config", "opencode", "opencode.json")
}

// openCodeOrchestratorPrompt returns the decoded managed orchestrator prompt.
// Reading the raw settings bytes would not do: Go's JSON encoder escapes "<" to
// "<", so the managed markers only exist as such in the decoded string the
// agent actually loads.
func openCodeOrchestratorPrompt(t *testing.T, home string) string {
	t.Helper()

	var settings struct {
		Agent map[string]struct {
			Prompt string `json:"prompt"`
		} `json:"agent"`
	}
	if err := json.Unmarshal([]byte(readTextFile(t, openCodeSettingsPath(home))), &settings); err != nil {
		t.Fatalf("decode OpenCode settings error = %v", err)
	}
	return settings.Agent[opencodedefault.ManagedAgent].Prompt
}

func TestRemoteAuthorizationLeavesPiPackagePromptUntouched(t *testing.T) {
	home := t.TempDir()
	path := systemPromptFileFor(t, home, model.AgentPi)
	const personal = "Package-owned Pi instructions\n"
	mustWriteFile(t, path, []byte(personal))
	runInstallInjectionSteps(t, newTestInstallRuntime(t, home, model.Selection{Agents: []model.AgentID{model.AgentPi}}))
	runSyncInjectionSteps(t, home, model.Selection{Agents: []model.AgentID{model.AgentPi}})
	if readTextFile(t, path) != personal {
		t.Fatal("install/sync modified Pi's package-owned primary carrier")
	}
}

func TestInstallRemoteAuthorizationIndependentOfComponents(t *testing.T) {
	for _, persona := range []model.PersonaID{"", model.PersonaCustom} {
		t.Run(string(persona), func(t *testing.T) {
			home := t.TempDir()
			selection := model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}, Persona: persona}
			if persona != "" {
				selection.Components = []model.ComponentID{model.ComponentPersona}
			}
			runInstallInjectionSteps(t, newTestInstallRuntime(t, home, selection))
			prompt := readTextFile(t, systemPromptFileFor(t, home, model.AgentClaudeCode))
			if !strings.Contains(prompt, "<!-- gentle-ai:remote-authorization -->") {
				t.Fatal("install omitted remote authorization without SDD/default persona")
			}
		})
	}
}

func TestInstallDeliversRoutingGuidanceWithoutSDDComponent(t *testing.T) {
	home := t.TempDir()

	rt := newTestInstallRuntime(t, home, model.Selection{
		Agents:     []model.AgentID{model.AgentClaudeCode},
		Components: []model.ComponentID{model.ComponentPersona},
		Persona:    model.PersonaGentleman,
	})
	runInstallInjectionSteps(t, rt)

	prompt := readTextFile(t, systemPromptFileFor(t, home, model.AgentClaudeCode))
	if !strings.Contains(prompt, routingOpenMarker) || !strings.Contains(prompt, routingCloseMarker) {
		t.Fatalf("install without the SDD component left the agent unrouted:\n%s", prompt)
	}
	if !strings.Contains(prompt, "Implementation Routing") {
		t.Fatalf("routing section is present but carries no routing guidance:\n%s", prompt)
	}
}

func TestInstallRoutingGuidanceIsIndependentOfSDDSelection(t *testing.T) {
	for _, tc := range []struct {
		name      string
		selection model.Selection
	}{
		{"no components", model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}}},
		{"persona selected", model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}, Components: []model.ComponentID{model.ComponentPersona}, Persona: model.PersonaGentleman}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			runInstallInjectionSteps(t, newTestInstallRuntime(t, home, tc.selection))
			prompt := readTextFile(t, systemPromptFileFor(t, home, model.AgentClaudeCode))
			if !strings.Contains(prompt, routingOpenMarker) || !strings.Contains(prompt, routingCloseMarker) || !strings.Contains(prompt, "Implementation Routing") {
				t.Fatalf("routing guidance missing from %s:\n%s", tc.name, prompt)
			}
			if strings.Contains(prompt, "<!-- gentle-ai:sdd-orchestrator -->") {
				t.Fatalf("retired SDD orchestration appeared in %s:\n%s", tc.name, prompt)
			}
		})
	}
}

func TestInstallStripsLegacyTriggerRulesSection(t *testing.T) {
	home := t.TempDir()

	promptPath := systemPromptFileFor(t, home, model.AgentClaudeCode)
	if err := os.MkdirAll(filepath.Dir(promptPath), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(promptPath), err)
	}
	seeded := filemerge.InjectMarkdownSection("# My own notes\n", "trigger-rules", "Retired WorkRun ceremony\n")
	if err := os.WriteFile(promptPath, []byte(seeded), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", promptPath, err)
	}

	runInstallInjectionSteps(t, newTestInstallRuntime(t, home, model.Selection{
		Agents: []model.AgentID{model.AgentClaudeCode},
	}))

	prompt := readTextFile(t, promptPath)
	if strings.Contains(prompt, legacyTriggerRulesOpenMarker) {
		t.Fatalf("legacy trigger-rules section survived the install:\n%s", prompt)
	}
	if strings.Contains(prompt, "Retired WorkRun ceremony") {
		t.Fatalf("legacy trigger-rules content survived the install:\n%s", prompt)
	}
	if !strings.Contains(prompt, "# My own notes") {
		t.Fatalf("stripping the legacy section destroyed unmanaged user content:\n%s", prompt)
	}
	if !strings.Contains(prompt, routingOpenMarker) {
		t.Fatalf("routing guidance missing after the legacy strip:\n%s", prompt)
	}
}

// ─── Workspace scope must not strand orchestrator-prompt guidance ──────────
//
// OpenCode and Kilocode only ever load the home-level settings document, so a
// workspace-scoped install that resolves their guidance against the workspace
// root writes a file the agent never reads (issue #1825). Guidance for these
// agents therefore resolves against the home directory in every scope, while
// every other agent keeps its workspace-scoped delivery.

// TestRoutingGuidancePathsExcludesAgentsWithoutSystemPrompt covers issue
// #4063: routing injection does not own Pi's APPEND_SYSTEM.md; cleanup backup
// coverage is asserted separately.
func TestRoutingGuidancePathsExcludesAgentsWithoutSystemPrompt(t *testing.T) {
	home := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{model.AgentPi, model.AgentClaudeCode})

	paths := routingGuidancePaths(home, "", ScopeGlobal, adapters)

	piPrompt := systemPromptFileFor(t, home, model.AgentPi)
	if containsPath(paths, piPrompt) {
		t.Fatalf("routingGuidancePaths() listed Pi's system prompt %q, a file the step no longer writes\npaths=%v", piPrompt, paths)
	}
	claudePrompt := systemPromptFileFor(t, home, model.AgentClaudeCode)
	if !containsPath(paths, claudePrompt) {
		t.Fatalf("routingGuidancePaths() lost Claude Code's prompt path %q\npaths=%v", claudePrompt, paths)
	}
}

// seedOpenCodeOrchestratorPrompt writes a minimal home settings document whose
// managed orchestrator agent already carries the given prompt.
func seedOpenCodeOrchestratorPrompt(t *testing.T, home, prompt string) {
	t.Helper()

	settingsPath := openCodeSettingsPath(home)
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(settingsPath), err)
	}
	payload, err := json.Marshal(map[string]any{
		"agent": map[string]any{
			opencodedefault.ManagedAgent: map[string]any{"prompt": prompt},
		},
	})
	if err != nil {
		t.Fatalf("marshal seeded settings error = %v", err)
	}
	if err := os.WriteFile(settingsPath, payload, 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", settingsPath, err)
	}
}

// ─── Routing guidance is part of the rollback contract ─────────────────────
//
// Routing guidance is installed for every configured agent, independently of
// the selected components. A selection whose components happen to cover the
// same file hid the gap; a selection with no components at all exposes it:
// without the routing path in the snapshot, install rewrites a file that was
// never backed up and a rollback cannot restore it.

func TestBackupTargetsIncludeRoutingGuidancePathsWithoutAnyComponent(t *testing.T) {
	home := t.TempDir()
	agent := model.AgentClaudeCode
	selection := model.Selection{Agents: []model.AgentID{agent}}
	resolved := planner.ResolvedPlan{Agents: selection.Agents}

	targets, err := backupTargets(home, "", ScopeGlobal, selection, resolved)
	if err != nil {
		t.Fatalf("backupTargets() error = %v", err)
	}

	routing, err := agentguidance.RoutingPathsWithOptions(home, agent, agentguidance.RoutingOptions{})
	if err != nil {
		t.Fatalf("RoutingPaths(%q) error = %v", agent, err)
	}
	if len(routing) == 0 {
		t.Fatalf("RoutingPaths(%q) returned no path; the test proves nothing", agent)
	}
	for _, path := range routing {
		if !containsPath(targets, path) {
			t.Fatalf("backupTargets missing routing guidance path %q\ntargets = %v", path, targets)
		}
	}
}

func TestBackupTargetsEngramClaudeIncludeRegistryAndLegacyMigrationSource(t *testing.T) {
	home := t.TempDir()
	selection := model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}, Components: []model.ComponentID{model.ComponentEngram}}
	resolved := planner.ResolvedPlan{Agents: selection.Agents, OrderedComponents: selection.Components}

	targets, err := backupTargets(home, "", ScopeGlobal, selection, resolved)
	if err != nil {
		t.Fatalf("backupTargets() error = %v", err)
	}
	for _, want := range []string{
		filepath.Join(home, ".claude.json"),
		filepath.Join(home, ".claude", "mcp", "engram.json"),
	} {
		if !containsPath(targets, want) {
			t.Fatalf("backupTargets missing Claude Engram path %q; targets=%v", want, targets)
		}
	}
}

func TestBackupTargetsClaudeContext7IncludeCleanupWithoutVerificationRequirement(t *testing.T) {
	for _, tc := range []struct {
		name          string
		scope         InstallScope
		sameWorkspace bool
		wantRoot      string
	}{
		{name: "user scope", scope: ScopeGlobal, wantRoot: "home"},
		{name: "workspace scope", scope: ScopeWorkspace, wantRoot: "workspace"},
		{name: "workspace is home", scope: ScopeWorkspace, sameWorkspace: true, wantRoot: "home"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			workspace := t.TempDir()
			if tc.sameWorkspace {
				workspace = home
			}
			selection := model.Selection{
				Agents:     []model.AgentID{model.AgentClaudeCode},
				Components: []model.ComponentID{model.ComponentContext7},
			}
			resolved := planner.ResolvedPlan{Agents: selection.Agents, OrderedComponents: selection.Components}
			adapters := resolveAdapters(selection.Agents)

			targets, err := backupTargets(home, workspace, tc.scope, selection, resolved)
			if err != nil {
				t.Fatalf("backupTargets() error = %v", err)
			}
			root := home
			if tc.wantRoot == "workspace" {
				root = workspace
			}
			// Retained routing hooks and Context7 cleanup share selected-scope settings.
			wantSettings := adapters[0].SettingsPath(root)
			if !containsPath(targets, wantSettings) {
				t.Fatalf("backupTargets missing cleanup path %q; targets=%v", wantSettings, targets)
			}

			verificationPaths := componentPathsWithWorkspaceScoped(home, workspace, tc.scope, selection, adapters, model.ComponentContext7)
			if containsPath(verificationPaths, wantSettings) {
				t.Fatalf("component verification must not require best-effort cleanup path %q; paths=%v", wantSettings, verificationPaths)
			}

			otherRoot := workspace
			if root == workspace {
				otherRoot = home
			}
			otherSettings := adapters[0].SettingsPath(otherRoot)
			if !tc.sameWorkspace && containsPath(targets, otherSettings) {
				t.Fatalf("backupTargets selected settings outside install scope; targets=%v", targets)
			}
		})
	}
}

func TestBackupTargetsContainNoDuplicatePaths(t *testing.T) {
	home := t.TempDir()
	agentIDs := []model.AgentID{model.AgentClaudeCode, model.AgentOpenCode, model.AgentKimi}
	selection := model.Selection{
		Agents:     agentIDs,
		Components: []model.ComponentID{model.ComponentSDD, model.ComponentEngram, model.ComponentPersona},
		SDDMode:    model.SDDModeSingle,
	}
	resolved := planner.ResolvedPlan{Agents: agentIDs, OrderedComponents: selection.Components}

	targets, err := backupTargets(home, "", ScopeGlobal, selection, resolved)
	if err != nil {
		t.Fatalf("backupTargets() error = %v", err)
	}

	assertNoDuplicatePaths(t, "backupTargets", targets)
}

func assertNoDuplicatePaths(t *testing.T, label string, paths []string) {
	t.Helper()

	seen := map[string]struct{}{}
	for _, path := range paths {
		if _, duplicate := seen[path]; duplicate {
			t.Fatalf("%s returned duplicate path %q\npaths = %v", label, path, paths)
		}
		seen[path] = struct{}{}
	}
}

func assertInstallPrepareRefusal(t *testing.T, result pipeline.ExecutionResult, backupRoot, home, settingsPath, content string) {
	t.Helper()
	if len(result.Prepare.Steps) != 1 {
		t.Fatalf("prepare recorded %d step(s), want only the failed settings validation: %#v", len(result.Prepare.Steps), result.Prepare.Steps)
	}
	last := result.Prepare.Steps[0]
	if last.StepID != "prepare:opencode-settings-validation" {
		t.Fatalf("first prepare step = %q, want the settings validation refusal before any other gate", last.StepID)
	}
	if last.Status != pipeline.StepStatusFailed || last.Err == nil {
		t.Fatalf("validation step = (%s, %v), want failed with an error", last.Status, last.Err)
	}
	if len(result.Apply.Steps) != 0 {
		t.Fatalf("apply ran %d step(s) after the settings refusal", len(result.Apply.Steps))
	}
	if got := readTextFile(t, settingsPath); got != content {
		t.Fatalf("settings changed by a refused install:\n got: %s\nwant: %s", got, content)
	}
	if entries, err := os.ReadDir(backupRoot); err != nil || len(entries) != 0 {
		t.Fatalf("pre-install snapshot taken before the settings refusal: %v (%v)", entries, err)
	}
	for _, path := range telemetryruntime.ManagedPaths(opencodeagent.NewAdapter().GlobalConfigDir(home)) {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("telemetry runtime asset created by a refused install: %s (%v)", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "opencode", "tui.json")); !os.IsNotExist(err) {
		t.Fatalf("plugin tui.json created by a refused install: %v", err)
	}
}

// backupTargets is the monolithic install snapshot plan these tests assert:
// installBackupTargets without the Claude module opt-in.
func backupTargets(homeDir, workspaceDir string, scope InstallScope, selection model.Selection, resolved planner.ResolvedPlan) ([]string, error) {
	return installBackupTargets(homeDir, workspaceDir, scope, selection, resolved, false)
}
