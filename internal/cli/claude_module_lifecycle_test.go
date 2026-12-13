package cli

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/components/agentguidance"
	"github.com/carsimax/gentle-claude/v5/internal/managedownership"
	"github.com/carsimax/gentle-claude/v5/internal/model"
	"github.com/carsimax/gentle-claude/v5/internal/planner"
)

// Install and sync retire an installed user-global Claude module pilot (the
// retired --claude-orchestrator-modules install option) behind the minimal
// block. They never create one; only the global Claude scope looks for its ledger.

// seedClaudeModulePilot lays down what a pilot-enabled global install left: a
// core that reads three modules, the modules and their ledger. It returns the
// nine paths the pilot plans: core, every known module name, ledger.
func seedClaudeModulePilot(t *testing.T, home string) []string {
	t.Helper()

	configDir := filepath.Join(home, ".claude")
	moduleDir := filepath.Join(configDir, "gentle-ai", "orchestrator")
	mustWriteFile(t, filepath.Join(configDir, "CLAUDE.md"), []byte("# My rules\n\n<!-- gentle-ai:orchestrator -->\ncore that reads "+moduleDir+"\n<!-- /gentle-ai:orchestrator -->\n"))
	files := map[string]string{}
	for _, name := range []string{"delegation", "verification", "writer"} {
		file := "orchestrator-" + name + ".md"
		content := []byte("module " + name + "\n")
		mustWriteFile(t, filepath.Join(moduleDir, file), content)
		files[file] = managedownership.Hash(content)
	}
	ledger, err := json.Marshal(map[string]any{"version": managedownership.Version, "files": files})
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, filepath.Join(moduleDir, ".gentle-ai-orchestrator-module-ownership.json"), append(ledger, '\n'))
	paths, err := agentguidance.ClaudeGlobalModulePaths(home)
	if err != nil || len(paths) != 9 {
		t.Fatalf("ClaudeGlobalModulePaths() = %v, %v; want the nine pilot paths", paths, err)
	}
	return paths
}

// changedPilotFile reports the first of paths whose snapshot entry differs,
// including a file that appeared or disappeared.
func changedPilotFile(t *testing.T, home string, paths []string, before, after map[string]string) string {
	t.Helper()

	for _, path := range paths {
		rel, err := filepath.Rel(home, path)
		if err != nil {
			t.Fatal(err)
		}
		if before[rel] != after[rel] {
			return path
		}
	}
	return ""
}

func claudeRoutingStep(home, workspace string, scope InstallScope, changed *[]string) agentRoutingGuidanceStep {
	return agentRoutingGuidanceStep{
		id:           "agent-guidance:" + string(model.AgentClaudeCode),
		agent:        model.AgentClaudeCode,
		homeDir:      home,
		workspaceDir: workspace,
		scope:        scope,
		changedFiles: changed,
	}
}

func TestClaudeInstalledModulePilotPlansNinePathsWithoutWriting(t *testing.T) {
	home := t.TempDir()
	want := seedClaudeModulePilot(t, home)
	before := snapshotTree(t, home)

	paths := routingGuidancePaths(home, "", ScopeGlobal, resolveAdapters([]model.AgentID{model.AgentClaudeCode}))

	if !slices.Equal(paths, want) {
		t.Fatalf("routingGuidancePaths(global Claude pilot) = %v, want the nine pilot paths %v", paths, want)
	}

	// Install and sync both snapshot through this planner before any write.
	selection := model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}}
	install, err := backupTargets(home, "", ScopeGlobal, selection, planner.ResolvedPlan{Agents: selection.Agents})
	if err != nil {
		t.Fatalf("backupTargets() error = %v", err)
	}
	sync, err := syncBackupTargetsScoped(home, "", ScopeGlobal, selection, resolveAdapters(selection.Agents))
	if err != nil {
		t.Fatalf("syncBackupTargetsScoped() error = %v", err)
	}
	for _, path := range want {
		if !containsPath(install, path) || !containsPath(sync, path) {
			t.Fatalf("pilot path %q missing from backup targets\ninstall = %v\nsync = %v", path, install, sync)
		}
	}
	if after := snapshotTree(t, home); !maps.Equal(after, before) {
		t.Fatalf("planning the pilot paths changed the home tree")
	}
}

func TestClaudeInstalledModulePilotLeavesOtherRoutingUnchanged(t *testing.T) {
	prompt := func(t *testing.T, root string, agent model.AgentID) []string {
		return []string{systemPromptFileFor(t, root, agent)}
	}
	for _, tc := range []struct {
		name   string
		pilot  bool
		agents []model.AgentID
		scope  InstallScope
		seed   func(t *testing.T, home string)
		want   func(t *testing.T, home, workspace string) []string
	}{
		{
			name:   "global Claude without ledger",
			agents: []model.AgentID{model.AgentClaudeCode},
			scope:  ScopeGlobal,
			want:   func(t *testing.T, home, _ string) []string { return prompt(t, home, model.AgentClaudeCode) },
		},
		{
			name:   "global Claude with a user file where the module directory would be",
			agents: []model.AgentID{model.AgentClaudeCode},
			scope:  ScopeGlobal,
			seed: func(t *testing.T, home string) {
				mustWriteFile(t, filepath.Join(home, ".claude", "gentle-ai"), []byte("user file\n"))
			},
			want: func(t *testing.T, home, _ string) []string { return prompt(t, home, model.AgentClaudeCode) },
		},
		{
			name:   "workspace Claude beside an installed pilot",
			pilot:  true,
			agents: []model.AgentID{model.AgentClaudeCode},
			scope:  ScopeWorkspace,
			want:   func(t *testing.T, _, workspace string) []string { return prompt(t, workspace, model.AgentClaudeCode) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			workspace := t.TempDir()
			if tc.pilot {
				seedClaudeModulePilot(t, home)
			}
			if tc.seed != nil {
				tc.seed(t, home)
			}
			homeBefore := snapshotTree(t, home)

			paths := routingGuidancePaths(home, workspace, tc.scope, resolveAdapters(tc.agents))
			if want := tc.want(t, home, workspace); !slices.Equal(paths, want) {
				t.Fatalf("routingGuidancePaths() = %v, want unchanged default delivery %v", paths, want)
			}
			if !slices.Contains(tc.agents, model.AgentClaudeCode) {
				return
			}

			if err := claudeRoutingStep(home, workspace, tc.scope, nil).Run(); err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			homeAfter := snapshotTree(t, home)
			for rel, entry := range homeBefore {
				if homeAfter[rel] != entry {
					t.Fatalf("routing step changed pre-existing %q: %q -> %q", rel, entry, homeAfter[rel])
				}
			}
			// The step retires a pilot but never creates one.
			moduleDir := filepath.Join(".claude", "gentle-ai", "orchestrator")
			if _, created := homeAfter[moduleDir]; created && !tc.pilot {
				t.Fatalf("routing step created module directory %q under home", moduleDir)
			}
			if _, err := os.Stat(filepath.Join(workspace, moduleDir)); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("routing step created module directory %q under the workspace (stat err = %v)", moduleDir, err)
			}
		})
	}
}

func TestClaudeInstalledModulePilotIsRetiredByGlobalRoutingStep(t *testing.T) {
	home := t.TempDir()
	paths := seedClaudeModulePilot(t, home)
	corePath := systemPromptFileFor(t, home, model.AgentClaudeCode)

	var changed []string
	if err := claudeRoutingStep(home, "", ScopeGlobal, &changed).Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	core := readTextFile(t, corePath)
	minimal, err := agentguidance.RenderOrchestrator(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(core, strings.TrimSpace(minimal)) || strings.Contains(core, "orchestrator-") || !strings.HasPrefix(core, "# My rules\n") {
		t.Fatalf("core is not the user text and the minimal block:\n%s", core)
	}
	for _, path := range paths[1:] {
		if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("pilot file %s survived the sync: %v", path, err)
		}
	}
	if !slices.Contains(changed, corePath) {
		t.Fatalf("changed files %v do not report the core", changed)
	}

	before := snapshotTree(t, home)
	changed = nil
	if err := claudeRoutingStep(home, "", ScopeGlobal, &changed).Run(); err != nil {
		t.Fatalf("second Run() error = %v", err)
	}
	if len(changed) != 0 || !maps.Equal(snapshotTree(t, home), before) {
		t.Fatalf("second run changed the tree or reported %v", changed)
	}
}

func TestClaudeInstalledModulePilotRetirementFailsClosedBeforeAnyWrite(t *testing.T) {
	t.Run("a module the user edited is kept", func(t *testing.T) {
		home := t.TempDir()
		paths := seedClaudeModulePilot(t, home)
		module := filepath.Join(filepath.Dir(paths[len(paths)-1]), "orchestrator-writer.md")
		mustWriteFile(t, module, []byte("user edit\n"))

		if err := claudeRoutingStep(home, "", ScopeGlobal, nil).Run(); err != nil {
			t.Fatalf("Run() error = %v", err)
		}
		if got := readTextFile(t, module); got != "user edit\n" {
			t.Fatalf("edited module = %q, want it kept", got)
		}
	})

	t.Run("uninspectable ledger", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("needs POSIX permissions enforced for the current user")
		}
		home := t.TempDir()
		paths := seedClaudeModulePilot(t, home)
		before := snapshotTree(t, home)
		dir := filepath.Dir(paths[len(paths)-1])
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, info.Mode().Perm()) })

		err = claudeRoutingStep(home, "", ScopeGlobal, nil).Run()
		planned := routingGuidancePaths(home, "", ScopeGlobal, resolveAdapters([]model.AgentID{model.AgentClaudeCode}))
		if chmodErr := os.Chmod(dir, info.Mode().Perm()); chmodErr != nil {
			t.Fatal(chmodErr)
		}
		if !errors.Is(err, fs.ErrPermission) {
			t.Fatalf("Run() with an uninspectable ledger error = %v, want permission failure", err)
		}
		if len(planned) != 0 {
			t.Fatalf("routingGuidancePaths() planned %v for a delivery the step refuses", planned)
		}
		if after := snapshotTree(t, home); !maps.Equal(after, before) {
			t.Fatal("failed routing step changed the home tree")
		}
	})

	t.Run("relative home", func(t *testing.T) {
		cwd := t.TempDir()
		t.Chdir(cwd)

		err := claudeRoutingStep("relative-home", "", ScopeGlobal, nil).Run()
		if !errors.Is(err, agentguidance.ErrInvalidTarget) {
			t.Fatalf("Run() with a relative home error = %v, want ErrInvalidTarget", err)
		}
		if entries, _ := os.ReadDir(cwd); len(entries) != 0 {
			t.Fatalf("failed routing step wrote relative to the working directory: %v", entries)
		}
	})
}
