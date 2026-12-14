package agentguidance

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/managedownership"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// Retiring the Claude module pilot behind the minimal block. The pilot itself is
// no longer installable, so these tests lay down the files an old install left.

const claudeNativeAgentSentinel = "native agent sentinel\n"

const pilotUserCore = "# My rules\n\nprefix text\n\n<!-- gentle-ai:orchestrator -->\nold core that reads orchestrator-delegation.md\n<!-- /gentle-ai:orchestrator -->\n\nsuffix text\n"

func writeTestFile(t *testing.T, path, content string, mode fs.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	// WriteFile keeps the mode of a file that already exists.
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func assertFile(t *testing.T, path, want string, mode fs.FileMode) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != want {
		t.Fatalf("%s = %q, %v; want %q", path, data, err, want)
	}
	if runtime.GOOS == "windows" {
		return // Windows has no POSIX permission bits to compare.
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != mode {
		t.Fatalf("%s mode = %v, %v; want %v", path, info, err, mode)
	}
}

type treeEntry struct {
	mode fs.FileMode
	data string
}

func snapshotTree(t *testing.T, root string) map[string]treeEntry {
	t.Helper()
	tree := map[string]treeEntry{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		entry := treeEntry{mode: info.Mode()}
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			entry.data = string(data)
		}
		tree[path] = entry
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

// installClaudeModulePilot lays down what the retired pilot left in a fresh
// home: a core pointing at two modules, those modules, their ledger, and a
// native agent that retirement must never touch.
func installClaudeModulePilot(t *testing.T) (home, configDir, moduleDir string, modules []string) {
	t.Helper()
	home = t.TempDir()
	configDir = filepath.Join(home, ".claude")
	moduleDir = filepath.Join(configDir, "gentle-ai", "orchestrator")
	writeTestFile(t, filepath.Join(configDir, "CLAUDE.md"), pilotUserCore, 0o600)
	writeTestFile(t, filepath.Join(configDir, "agents", "review-risk.md"), claudeNativeAgentSentinel, 0o600)
	files := map[string]string{}
	for _, name := range []string{"delegation", "writer"} {
		file := orchestratorModuleFile(name)
		content := "module " + name + "\n"
		writeTestFile(t, filepath.Join(moduleDir, file), content, 0o644)
		files[file] = managedownership.Hash([]byte(content))
		modules = append(modules, filepath.Join(moduleDir, file))
	}
	ledger, err := json.MarshalIndent(map[string]any{"version": managedownership.Version, "files": files}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(moduleDir, orchestratorModuleLedgerName), string(ledger)+"\n", 0o644)
	return home, configDir, moduleDir, modules
}

func TestRetireClaudeGlobalModulesReplacesCoreWithMinimalBlock(t *testing.T) {
	home, configDir, moduleDir, modules := installClaudeModulePilot(t)
	corePath := filepath.Join(configDir, "CLAUDE.md")
	ledgerPath := filepath.Join(moduleDir, orchestratorModuleLedgerName)

	paths, err := ClaudeGlobalModulePaths(home)
	if err != nil || len(paths) != 1+len(orchestratorModuleNames)+1 || paths[0] != corePath || paths[len(paths)-1] != ledgerPath {
		t.Fatalf("ClaudeGlobalModulePaths = %v, %v; want the core, every known module and the ledger", paths, err)
	}

	result, err := RetireClaudeGlobalModules(home)
	want := append(append([]string{corePath}, modules...), ledgerPath)
	if err != nil || !result.Changed || !reflect.DeepEqual(result.Files, want) {
		t.Fatalf("retire = %+v, %v; want changed files %v", result, err, want)
	}

	minimal, err := RenderOrchestrator(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	assertFile(t, corePath, injectOrchestratorSection(pilotUserCore, minimal), 0o600)
	if data, _ := os.ReadFile(corePath); strings.Contains(string(data), "orchestrator-delegation.md") {
		t.Fatal("core still points at a module")
	}
	for _, path := range append(modules, ledgerPath) {
		assertPathRetired(t, path)
	}
	assertFile(t, filepath.Join(configDir, "agents", "review-risk.md"), claudeNativeAgentSentinel, 0o600)
	// Nothing else lived there, so the emptied pilot directories go too.
	assertPathRetired(t, moduleDir)
	assertPathRetired(t, filepath.Dir(moduleDir))

	before := snapshotTree(t, home)
	again, err := RetireClaudeGlobalModules(home)
	if paths, _ := ClaudeGlobalModulePaths(home); err != nil || again.Changed || len(again.Files) != 0 || paths != nil {
		t.Fatalf("second retire = %+v, %v (paths %v); want a no-op", again, err, paths)
	}
	if after := snapshotTree(t, home); !reflect.DeepEqual(after, before) {
		t.Fatal("second retire changed the tree")
	}
}

func TestRetireClaudeGlobalModulesKeepsFilesItDoesNotOwn(t *testing.T) {
	home, configDir, moduleDir, modules := installClaudeModulePilot(t)
	modified := modules[0]
	unowned := filepath.Join(moduleDir, orchestratorModuleFile("tracking"))
	unknown := filepath.Join(moduleDir, "notes.md")
	writeTestFile(t, modified, "user edit\n", 0o640)
	writeTestFile(t, unowned, "user module\n", 0o644)
	writeTestFile(t, unknown, "user notes\n", 0o644)

	result, err := RetireClaudeGlobalModules(home)
	for _, kept := range []string{modified, unowned} {
		for _, file := range result.Files {
			if file == kept {
				t.Errorf("retire reported kept file %s as changed", kept)
			}
		}
	}
	if err != nil || !result.Changed {
		t.Fatalf("retire = %+v, %v; want a change", result, err)
	}
	assertFile(t, modified, "user edit\n", 0o640)
	assertFile(t, unowned, "user module\n", 0o644)
	assertFile(t, unknown, "user notes\n", 0o644)
	assertPathRetired(t, modules[1])
	assertPathRetired(t, filepath.Join(moduleDir, orchestratorModuleLedgerName))
	// The kept files keep their directories.
	assertFile(t, unknown, "user notes\n", 0o644)
	if data, _ := os.ReadFile(filepath.Join(configDir, "CLAUDE.md")); strings.Contains(string(data), "orchestrator-delegation.md") {
		t.Fatal("core still points at a module")
	}
}

func TestRetireClaudeGlobalModulesWithoutLedgerChangesNothing(t *testing.T) {
	home := t.TempDir()
	if _, err := InjectRoutingWithOptions(home, model.AgentClaudeCode, RoutingOptions{}); err != nil {
		t.Fatal(err)
	}
	// A module-named file without a ledger is never claimed.
	stray := filepath.Join(home, ".claude", "gentle-ai", "orchestrator", orchestratorModuleFile("delegation"))
	writeTestFile(t, stray, "user file\n", 0o644)
	before := snapshotTree(t, home)

	paths, pathsErr := ClaudeGlobalModulePaths(home)
	result, err := RetireClaudeGlobalModules(home)
	if paths != nil || pathsErr != nil || err != nil || result.Changed || len(result.Files) != 0 {
		t.Fatalf("paths %v, %v; retire = %+v, %v; want a no-op", paths, pathsErr, result, err)
	}
	if after := snapshotTree(t, home); !reflect.DeepEqual(after, before) {
		t.Fatal("retire without a ledger changed the tree")
	}
}

// A user file where a module directory would be means there is no ledger; it
// must not fail, or the uninstall of every agent is cancelled.
func TestClaudeGlobalModulesUserFileAncestorMeansNoLedger(t *testing.T) {
	for _, ancestor := range []string{"gentle-ai", filepath.Join("gentle-ai", "orchestrator")} {
		t.Run(ancestor, func(t *testing.T) {
			home := t.TempDir()
			writeTestFile(t, filepath.Join(home, ".claude", "CLAUDE.md"), pilotUserCore, 0o600)
			writeTestFile(t, filepath.Join(home, ".claude", ancestor), "user file\n", 0o644)
			before := snapshotTree(t, home)

			paths, pathsErr := ClaudeGlobalModulePaths(home)
			result, err := RetireClaudeGlobalModules(home)
			if paths != nil || pathsErr != nil || err != nil || result.Changed || len(result.Files) != 0 {
				t.Fatalf("paths %v, %v; retire = %+v, %v; want a no-op", paths, pathsErr, result, err)
			}
			if after := snapshotTree(t, home); !reflect.DeepEqual(after, before) {
				t.Fatal("retire changed the user file or the core")
			}
		})
	}
}

func TestRetireClaudeGlobalModulesFailsClosedBeforeAnyWrite(t *testing.T) {
	ledgerOf := func(dir string) string { return filepath.Join(dir, orchestratorModuleLedgerName) }
	cases := map[string]func(t *testing.T, moduleDir string){
		"invalid ledger": func(t *testing.T, dir string) { writeTestFile(t, ledgerOf(dir), "{not json", 0o644) },
		"ledger is a directory": func(t *testing.T, dir string) {
			if err := os.Remove(ledgerOf(dir)); err != nil || os.Mkdir(ledgerOf(dir), 0o755) != nil {
				t.Fatal("replace ledger with a directory")
			}
		},
		"symlinked module directory": func(t *testing.T, dir string) {
			if err := os.Rename(dir, dir+".real"); err != nil || os.Symlink(dir+".real", dir) != nil {
				t.Fatal("replace module directory with a symlink")
			}
		},
	}
	for name, corrupt := range cases {
		t.Run(name, func(t *testing.T) {
			home, _, moduleDir, _ := installClaudeModulePilot(t)
			corrupt(t, moduleDir)
			before := snapshotTree(t, home)
			result, err := RetireClaudeGlobalModules(home)
			if err == nil || result.Changed {
				t.Fatalf("retire = %+v, %v; want a failure without changes", result, err)
			}
			if after := snapshotTree(t, home); !reflect.DeepEqual(after, before) {
				t.Fatal("failed retire changed the tree")
			}
		})
	}
	if _, err := RetireClaudeGlobalModules("relative-home"); !errors.Is(err, ErrInvalidTarget) {
		t.Fatalf("relative home error = %v, want ErrInvalidTarget", err)
	}
}

// Only an empty directory is removed: a user file next to the pilot's module
// directory keeps gentle-ai/, while the emptied orchestrator/ still goes.
func TestRetireClaudeGlobalModulesRemovesOnlyEmptyDirectories(t *testing.T) {
	home, _, moduleDir, _ := installClaudeModulePilot(t)
	sibling := filepath.Join(filepath.Dir(moduleDir), "notes.md")
	writeTestFile(t, sibling, "user notes\n", 0o644)

	if _, err := RetireClaudeGlobalModules(home); err != nil {
		t.Fatalf("retire: %v", err)
	}
	assertPathRetired(t, moduleDir)
	assertFile(t, sibling, "user notes\n", 0o644)
}
