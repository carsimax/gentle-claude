package system

import (
	"os"
	"path/filepath"
	"testing"
)

// TestScanConfigs_ReportsOnlyClaudeCode pins the Claude-only fork: the scan
// lists exactly the claude-code config root, whatever other runtime directories
// exist on disk.
func TestScanConfigs_ReportsOnlyClaudeCode(t *testing.T) {
	home := t.TempDir()
	for _, rel := range []string{".claude", ".config/opencode", ".codex", ".kimi"} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0o755); err != nil {
			t.Fatalf("MkdirAll(%q): %v", rel, err)
		}
	}

	configs := ScanConfigs(home)

	want := ConfigState{Agent: "claude-code", Path: filepath.Join(home, ".claude"), Exists: true, IsDirectory: true}
	if len(configs) != 1 || configs[0] != want {
		t.Fatalf("ScanConfigs() = %+v, want [%+v]", configs, want)
	}
}

// TestScanConfigs_ExistsFalseWhenDirAbsent verifies that an absent Claude
// config directory is still listed with Exists=false and a non-empty Path.
func TestScanConfigs_ExistsFalseWhenDirAbsent(t *testing.T) {
	home := t.TempDir()

	configs := ScanConfigs(home)

	if len(configs) != 1 || configs[0].Agent != "claude-code" {
		t.Fatalf("ScanConfigs() = %+v, want a single claude-code entry", configs)
	}
	if configs[0].Path == "" || configs[0].Exists || configs[0].IsDirectory {
		t.Errorf("ScanConfigs() claude-code = %+v, want non-empty Path, Exists=false, IsDirectory=false", configs[0])
	}
}
