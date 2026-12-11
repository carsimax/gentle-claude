package cli

import (
	"io"
	"path/filepath"
	"testing"
)

// installTestHome isolates an install or sync test: a temporary home, no
// external commands and no binaries on PATH.
func installTestHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	// GGA resolves its Windows config from APPDATA, not osUserHomeDir.
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	oldHome, oldRun, oldLookPath := osUserHomeDir, runCommand, cmdLookPath
	osUserHomeDir = func() (string, error) { return home, nil }
	runCommand = func(string, ...string) error { return nil }
	cmdLookPath = missingBinaryLookPath
	t.Cleanup(func() {
		osUserHomeDir, runCommand, cmdLookPath = oldHome, oldRun, oldLookPath
	})
	return home
}

// cliHome points every home-derived environment variable at one temporary
// directory and routes osUserHomeDir to it.
func cliHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "appdata"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "localappdata"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg-config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "xdg-data"))
	original := osUserHomeDir
	osUserHomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { osUserHomeDir = original })
	return home
}

// noRead fails the test when anything reads from it.
type noRead struct{ t *testing.T }

func (r noRead) Read([]byte) (int, error) {
	r.t.Fatal("read event without permission")
	return 0, io.EOF
}
