package uninstall

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func TestPersonaUninstallRemovesOnlyManagedAttribution(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want map[string]any // nil means the file is gone
	}{
		{"blank pair is removed", `{"outputStyle":"Neutral","attribution":{"commit":"","pr":""},"theme":"dark"}`, map[string]any{"theme": "dark"}},
		{"user commit value is kept", `{"attribution":{"commit":"mine","pr":""}}`, map[string]any{"attribution": map[string]any{"commit": "mine"}}},
		{"non-object attribution is kept", `{"attribution":false,"theme":"dark"}`, map[string]any{"attribution": false, "theme": "dark"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, home := claudeModuleUninstallFixture(t, false)
			path := filepath.Join(home, ".claude", "settings.json")
			if err := os.WriteFile(path, []byte(tc.in), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.PartialUninstall([]model.AgentID{model.AgentClaudeCode}, []model.ComponentID{model.ComponentPersona}); err != nil {
				t.Fatalf("PartialUninstall() error = %v", err)
			}
			got := readJSONFileForTest(t, path)
			if len(got) != len(tc.want) {
				t.Fatalf("settings = %#v, want %#v", got, tc.want)
			}
			for key, want := range tc.want {
				gotJSON, wantJSON := jsonString(t, got[key]), jsonString(t, want)
				if gotJSON != wantJSON {
					t.Fatalf("settings[%q] = %s, want %s", key, gotJSON, wantJSON)
				}
			}
		})
	}
}

func jsonString(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
