package cli

import (
	"encoding/json"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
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

// releasedOpenCodeSDDAgents reads the agent map of a real v3.7.0 OpenCode
// render (multi mode plus a "fallback" profile): shape "v1" is the `agent`
// map, "v2" the plural native `agents` map 3.7.0 wrote when it detected a
// native config (#5182). Orchestrator and reviewer prompts are trimmed to
// their opening lines; every sdd-* phase entry is byte-for-byte as rendered.
func releasedOpenCodeSDDAgents(t *testing.T, shape string, names ...string) map[string]any {
	t.Helper()
	root, err := filemerge.UnmarshalJSONObject(releasedSDDRender(t, "opencode-"+shape+".json"))
	if err != nil {
		t.Fatal(err)
	}
	key := "agent"
	if shape == "v2" {
		key = "agents"
	}
	all, _ := root[key].(map[string]any)
	picked := map[string]any{}
	for _, name := range names {
		entry, ok := all[name]
		if !ok {
			t.Fatalf("fixture %s has no %s.%s", shape, key, name)
		}
		picked[name] = entry
	}
	return picked
}

func indentedJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.MarshalIndent(value, "  ", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

var userSDDInit = map[string]any{"mode": "subagent", "description": "My own init", "prompt": "Initialize the way I like."}
