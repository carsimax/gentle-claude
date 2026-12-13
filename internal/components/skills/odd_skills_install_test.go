package skills

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// The ODD workflow and the RDD review lifecycle are on-demand skills: they must
// install by default for Claude, references included.
func TestODDSkillsAreDefaultFoundationSkills(t *testing.T) {
	for _, preset := range []model.PresetID{model.PresetFullGentleman, model.PresetEcosystemOnly, "", "unknown"} {
		present := make(map[model.SkillID]bool)
		for _, id := range SkillsForPreset(preset) {
			present[id] = true
		}
		for _, id := range []model.SkillID{model.SkillODDWorkflow, model.SkillRDDReview} {
			if !present[id] {
				t.Errorf("SkillsForPreset(%q) missing default skill %q", preset, id)
			}
		}
	}
}

func TestInjectInstallsODDSkillsWithReferencesForClaude(t *testing.T) {
	home := t.TempDir()

	if _, err := Inject(home, claudeAdapter(), SkillsForPreset(model.PresetFullGentleman)); err != nil {
		t.Fatalf("Inject() error = %v", err)
	}

	skillsDir := filepath.Join(home, ".claude", "skills")
	for _, path := range []string{
		filepath.Join(skillsDir, "odd-workflow", "SKILL.md"),
		filepath.Join(skillsDir, "odd-workflow", "references", "delegation.md"),
		filepath.Join(skillsDir, "odd-workflow", "references", "odd-reference.md"),
		filepath.Join(skillsDir, "rdd-review", "SKILL.md"),
	} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("expected installed skill file %q: %v", path, err)
		}
		if info.Size() == 0 {
			t.Fatalf("installed skill file %q is empty", path)
		}
	}
}
