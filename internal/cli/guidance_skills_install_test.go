package cli

import (
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// The minimal CLAUDE.md block points at the odd-workflow and rdd-review
// skills, so every install that writes the block must install exactly those
// skills, whatever components or skills were selected.

func installedSkillFiles(t *testing.T, home string) []string {
	t.Helper()

	root := filepath.Join(home, ".claude", "skills")
	var found []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "SKILL.md" {
			rel, _ := filepath.Rel(root, path)
			found = append(found, filepath.ToSlash(rel))
		}
		return nil
	})
	slices.Sort(found)
	return found
}

func TestInstallPlacesGuidanceSkillsWheneverTheGuidanceIsInstalled(t *testing.T) {
	guidanceOnly := []string{"odd-workflow/SKILL.md", "rdd-review/SKILL.md"}
	cases := []struct {
		name      string
		selection model.Selection
		want      []string
	}{
		{"minimal preset", model.Selection{Preset: model.PresetMinimal, Components: []model.ComponentID{model.ComponentEngram}}, guidanceOnly},
		{"custom without skills", model.Selection{Preset: model.PresetCustom, Components: []model.ComponentID{model.ComponentSkills}}, guidanceOnly},
		{"custom with explicit skill", model.Selection{Preset: model.PresetCustom, Components: []model.ComponentID{model.ComponentSkills}, Skills: []model.SkillID{model.SkillGoTesting}}, []string{"go-testing/SKILL.md", "odd-workflow/SKILL.md", "rdd-review/SKILL.md"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			previousRun, previousLookPath := runCommand, cmdLookPath
			t.Cleanup(func() { runCommand, cmdLookPath = previousRun, previousLookPath })
			runCommand = func(string, ...string) error { return nil }
			cmdLookPath = func(string) (string, error) { return "", exec.ErrNotFound }
			home := t.TempDir()
			tc.selection.Agents = []model.AgentID{model.AgentClaudeCode}
			rt := newTestInstallRuntime(t, home, tc.selection)
			runInstallInjectionSteps(t, rt)
			if got := installedSkillFiles(t, home); !slices.Equal(got, tc.want) {
				t.Fatalf("installed SKILL.md files = %v, want %v", got, tc.want)
			}
			prompt := readTextFile(t, systemPromptFileFor(t, home, model.AgentClaudeCode))
			for _, pointer := range []string{"`odd-workflow` skill", "`rdd-review` skill"} {
				if !strings.Contains(prompt, pointer) {
					t.Fatalf("guidance lost pointer %s", pointer)
				}
			}
		})
	}
}

func TestSyncPlacesGuidanceSkills(t *testing.T) {
	home := t.TempDir()
	selection := model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}, Preset: model.PresetMinimal}
	rt, err := newSyncRuntimeWithScope(home, selection, ScopeGlobal)
	if err != nil {
		t.Fatalf("newSyncRuntimeWithScope() error = %v", err)
	}
	ran := 0
	for _, step := range rt.stagePlan().Apply {
		if _, ok := step.(nativeReviewAgentStep); !ok {
			continue
		}
		ran++
		if err := step.Run(); err != nil {
			t.Fatalf("Run(%s) error = %v", step.ID(), err)
		}
	}
	if ran == 0 {
		t.Fatal("sync plan has no native review step")
	}
	want := []string{"odd-workflow/SKILL.md", "rdd-review/SKILL.md"}
	if got := installedSkillFiles(t, home); !slices.Equal(got, want) {
		t.Fatalf("synced SKILL.md files = %v, want %v", got, want)
	}
}

func TestInstallBackupTargetsCoverGuidanceSkills(t *testing.T) {
	home := t.TempDir()
	selection := model.Selection{Agents: []model.AgentID{model.AgentClaudeCode}, Preset: model.PresetMinimal, Components: []model.ComponentID{model.ComponentEngram}}
	paths, err := installBackupTargets(home, "", ScopeGlobal, selection, newTestInstallRuntime(t, home, selection).resolved)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"odd-workflow", "rdd-review"} {
		if !slices.Contains(paths, filepath.Join(home, ".claude", "skills", name, "SKILL.md")) {
			t.Fatalf("install backup targets omit the %s skill", name)
		}
	}
}
