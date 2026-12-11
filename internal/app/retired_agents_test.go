package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/app"
	"github.com/gentleman-programming/gentle-ai/v5/internal/state"
)

const unsupportedRuntimeText = "unsupported runtime: only claude-code is supported"

var retiredAgentIDs = []string{"pi", "opencode", "codex", "conductor", "cursor", "gemini", "gemini-cli", "kiro", "kiro-ide", "windsurf", "foo"}

func stateFiles(home string) []string {
	var found []string
	_ = filepath.Walk(home, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && info.Name() == "state.json" {
			found = append(found, p)
		}
		return nil
	})
	return found
}

func TestRetiredAgentsAreRejectedBeforeAnyWrite(t *testing.T) {
	for _, agent := range retiredAgentIDs {
		for _, command := range [][]string{
			{"install", "--agent", agent, "--preset", "minimal"},
			{"sync", "--agent", agent},
		} {
			t.Run(command[0]+"/"+agent, func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("HOME", home)
				t.Setenv("GENTLE_AI_HOME", home)
				var out bytes.Buffer
				err := app.RunArgs(command, &out)
				if err == nil {
					t.Fatalf("%v succeeded, want error containing %q", command, unsupportedRuntimeText)
				}
				if !strings.Contains(err.Error(), unsupportedRuntimeText) {
					t.Fatalf("error = %q, want it to contain %q", err.Error(), unsupportedRuntimeText)
				}
				if agent == "foo" {
					if want := unsupportedRuntimeText + `: "foo"`; err.Error() != want {
						t.Fatalf("error = %q, want exactly %q", err.Error(), want)
					}
				}
				if found := stateFiles(home); len(found) != 0 {
					t.Fatalf("rejected %s wrote state: %v", command[0], found)
				}
			})
		}
	}
}

func TestUninstallRejectsRetiredAgentsWithoutWrites(t *testing.T) {
	for _, agent := range []string{"opencode", "foo"} {
		t.Run(agent, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("GENTLE_AI_HOME", home)
			var out bytes.Buffer
			err := app.RunArgs([]string{"uninstall", "--agent", agent, "-y"}, &out)
			if err == nil {
				t.Fatalf("uninstall --agent %s succeeded", agent)
			}
			if want := unsupportedRuntimeText + `: "` + agent + `"`; err.Error() != want {
				t.Fatalf("error = %q, want exactly %q", err.Error(), want)
			}
			if entries, _ := os.ReadDir(home); len(entries) != 0 {
				t.Fatalf("rejected uninstall wrote into HOME: %v", entries)
			}
		})
	}
}

func TestUninstallAllDropsRetiredAgentIDsFromState(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("GENTLE_AI_HOME", filepath.Join(home, ".gentle-ai"))
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{"claude-code", "opencode", "codex", "kiro-ide"}}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := app.RunArgs([]string{"uninstall", "--all", "-y"}, &out); err != nil {
		t.Fatalf("uninstall --all: %v\n%s", err, out.String())
	}
	got, err := state.Read(home)
	if err != nil {
		t.Fatalf("read state: %v", err)
	}
	if len(got.InstalledAgents) != 0 {
		t.Fatalf("installed_agents = %v, want none after uninstall --all", got.InstalledAgents)
	}
}
