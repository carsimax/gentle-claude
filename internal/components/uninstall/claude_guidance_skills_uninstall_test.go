package uninstall

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/agents/claude"
	"github.com/carsimax/gentle-claude/v5/internal/components/skills"
	"github.com/carsimax/gentle-claude/v5/internal/model"
	"github.com/carsimax/gentle-claude/v5/internal/state"
)

// The guidance skills install with the guidance block whatever the selection,
// so removing the skills component must remove them as well.
func TestUninstallRemovesGuidanceSkills(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	adapter := claude.NewAdapter()
	if _, err := skills.Inject(home, adapter, skills.GuidanceSkills()); err != nil {
		t.Fatal(err)
	}
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{string(model.AgentClaudeCode)}}); err != nil {
		t.Fatal(err)
	}
	svc, err := NewService(home, t.TempDir(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	svc.snapshotter = stubSnapshotter{}

	if _, err := svc.PartialUninstall([]model.AgentID{model.AgentClaudeCode}, []model.ComponentID{model.ComponentSkills}); err != nil {
		t.Fatal(err)
	}
	for _, id := range skills.GuidanceSkills() {
		if _, err := os.Lstat(filepath.Join(adapter.SkillsDir(home), string(id))); !os.IsNotExist(err) {
			t.Errorf("guidance skill %s still present after uninstall: %v", id, err)
		}
	}
}
