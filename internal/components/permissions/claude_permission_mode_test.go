package permissions

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

func readSettings(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func writeSettings(t *testing.T, content string) (home, path string) {
	t.Helper()
	home = t.TempDir()
	path = TargetPath(home, claudeAdapter())
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return home, path
}

func denyOf(t *testing.T, settings map[string]any) []string {
	t.Helper()
	perms, _ := settings["permissions"].(map[string]any)
	raw, _ := perms["deny"].([]any)
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		out = append(out, v.(string))
	}
	return out
}

const userSettings = `{
  "theme": "dark",
  "permissions": {
    "allow": ["Bash(ls:*)"],
    "deny": ["Bash(curl:*)", "Read(.env)"]
  }
}
`

func TestChuckNorrisRemovesOnlyGentleAIDenyEntries(t *testing.T) {
	home, path := writeSettings(t, userSettings)
	if _, err := InjectWithMode(home, claudeAdapter(), model.ClaudePermissionChuckNorris, ""); err != nil {
		t.Fatal(err)
	}
	got := readSettings(t, path)
	perms := got["permissions"].(map[string]any)
	if perms["defaultMode"] != "bypassPermissions" {
		t.Fatalf("defaultMode = %v", perms["defaultMode"])
	}
	if deny := denyOf(t, got); !reflect.DeepEqual(deny, []string{"Bash(curl:*)"}) {
		t.Fatalf("deny = %v; want only the user entry", deny)
	}
	if !reflect.DeepEqual(perms["allow"], []any{"Bash(ls:*)"}) || got["theme"] != "dark" {
		t.Fatalf("other keys changed: %v", got)
	}
}

func TestChuckNorrisOnFreshFileSeedsNoGentleAIDeny(t *testing.T) {
	home := t.TempDir()
	if _, err := InjectWithMode(home, claudeAdapter(), model.ClaudePermissionChuckNorris, ""); err != nil {
		t.Fatal(err)
	}
	got := readSettings(t, TargetPath(home, claudeAdapter()))
	perms := got["permissions"].(map[string]any)
	if perms["defaultMode"] != "bypassPermissions" || len(denyOf(t, got)) != 0 {
		t.Fatalf("settings = %v", got)
	}
}

func TestChuckNorrisToSuperYoloReaddsGentleAIDenyWithoutDuplicates(t *testing.T) {
	home, path := writeSettings(t, userSettings)
	if _, err := InjectWithMode(home, claudeAdapter(), model.ClaudePermissionChuckNorris, ""); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []model.ClaudePermissionMode{model.ClaudePermissionSuperYolo, model.ClaudePermissionYolo} {
		if _, err := InjectWithMode(home, claudeAdapter(), mode, model.ClaudePermissionChuckNorris); err != nil {
			t.Fatal(err)
		}
		deny := denyOf(t, readSettings(t, path))
		seen := map[string]int{}
		for _, d := range deny {
			seen[d]++
		}
		for d, n := range seen {
			if n != 1 {
				t.Fatalf("%q appears %d times in %v", d, n, deny)
			}
		}
		if seen["Bash(curl:*)"] != 1 {
			t.Fatalf("user entry lost: %v", deny)
		}
		for _, want := range claudeOverlayDeny() {
			if seen[want] != 1 {
				t.Fatalf("gentle-ai entry %q missing: %v", want, deny)
			}
		}
		if len(deny) != len(claudeOverlayDeny())+1 {
			t.Fatalf("deny = %v", deny)
		}
		// Re-run the transition: still no duplicates.
		if _, err := InjectWithMode(home, claudeAdapter(), mode, model.ClaudePermissionChuckNorris); err != nil {
			t.Fatal(err)
		}
		if again := denyOf(t, readSettings(t, path)); len(again) != len(deny) {
			t.Fatalf("second run changed deny: %v", again)
		}
		if _, err := InjectWithMode(home, claudeAdapter(), model.ClaudePermissionChuckNorris, ""); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSuperYoloAndYoloMatchBaseInjectionByteForByte(t *testing.T) {
	for name, content := range map[string]string{
		"user deny":  userSettings,
		"no deny":    "{\"theme\":\"dark\"}\n",
		"stale deny": "{\"permissions\":{\"deny\":[\"Read(.ssh/*)\",\"Bash(x)\"]}}\n",
		"fresh":      "",
	} {
		t.Run(name, func(t *testing.T) {
			baseHome := t.TempDir()
			basePath := TargetPath(baseHome, claudeAdapter())
			if content != "" {
				_ = os.MkdirAll(filepath.Dir(basePath), 0o755)
				if err := os.WriteFile(basePath, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Inject(baseHome, claudeAdapter()); err != nil {
				t.Fatal(err)
			}
			want, _ := os.ReadFile(basePath)
			for _, mode := range []model.ClaudePermissionMode{"", model.ClaudePermissionSuperYolo, model.ClaudePermissionYolo} {
				for _, prev := range []model.ClaudePermissionMode{"", model.ClaudePermissionSuperYolo, model.ClaudePermissionYolo} {
					home := t.TempDir()
					p := TargetPath(home, claudeAdapter())
					if content != "" {
						_ = os.MkdirAll(filepath.Dir(p), 0o755)
						if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
							t.Fatal(err)
						}
					}
					if _, err := InjectWithMode(home, claudeAdapter(), mode, prev); err != nil {
						t.Fatal(err)
					}
					got, _ := os.ReadFile(p)
					if !bytes.Equal(got, want) {
						t.Fatalf("mode %q prev %q differs from base:\n%s\nwant:\n%s", mode, prev, got, want)
					}
				}
			}
		})
	}
}
