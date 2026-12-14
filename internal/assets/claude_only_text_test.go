package assets

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// otherRuntimeName matches the retired agent runtimes this fork no longer
// supports. "Pi" is matched case-sensitively as a whole word.
var otherRuntimeName = regexp.MustCompile(`(?i:opencode|codex|kiro|gemini|windsurf|antigravity|hermes|kilocode|gentle-pi)|\bPi\b`)

// TestEmbeddedAssetsNameNoOtherRuntime keeps text that is installed for
// Claude Code from telling the agent about runtimes it can never run on.
func TestEmbeddedAssetsNameNoOtherRuntime(t *testing.T) {
	err := fs.WalkDir(FS, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, readErr := fs.ReadFile(FS, path)
		if readErr != nil {
			return readErr
		}
		for i, line := range strings.Split(string(data), "\n") {
			if loc := otherRuntimeName.FindString(line); loc != "" {
				t.Errorf("%s:%d names another runtime (%q)", path, i+1, loc)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
