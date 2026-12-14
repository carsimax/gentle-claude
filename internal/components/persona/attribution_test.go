package persona

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/assets"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

func readSettings(t *testing.T, home string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("settings is not valid JSON: %v\n%s", err, raw)
	}
	return out
}

func writeSettings(t *testing.T, home, content string) {
	t.Helper()
	path := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func attributionOf(t *testing.T, settings map[string]any) map[string]any {
	t.Helper()
	attribution, ok := settings["attribution"].(map[string]any)
	if !ok {
		t.Fatalf("settings.attribution is not an object: %#v", settings["attribution"])
	}
	return attribution
}

func TestInjectBlanksCommitAndPRAttribution(t *testing.T) {
	for _, persona := range []model.PersonaID{model.PersonaNeutral, model.PersonaGentleman} {
		t.Run(string(persona), func(t *testing.T) {
			home := t.TempDir()
			if _, err := Inject(home, claudeAdapter(), persona); err != nil {
				t.Fatalf("Inject() error = %v", err)
			}
			attribution := attributionOf(t, readSettings(t, home))
			for _, key := range []string{"commit", "pr"} {
				if value, ok := attribution[key].(string); !ok || value != "" {
					t.Fatalf("attribution.%s = %#v, want empty string", key, attribution[key])
				}
			}
		})
	}
}

func TestInjectKeepsUserAttributionAndOtherSettings(t *testing.T) {
	home := t.TempDir()
	writeSettings(t, home, `{"theme":"dark","attribution":{"commit":"Reviewed by me"}}`)
	if _, err := Inject(home, claudeAdapter(), model.PersonaNeutral); err != nil {
		t.Fatalf("Inject() error = %v", err)
	}
	settings := readSettings(t, home)
	attribution := attributionOf(t, settings)
	if attribution["commit"] != "Reviewed by me" {
		t.Fatalf("attribution.commit = %#v, want the user's value", attribution["commit"])
	}
	if value, ok := attribution["pr"].(string); !ok || value != "" {
		t.Fatalf("attribution.pr = %#v, want empty string for the unset key", attribution["pr"])
	}
	if settings["theme"] != "dark" || settings["outputStyle"] != "Neutral" {
		t.Fatalf("unrelated settings changed: %#v", settings)
	}
}

func TestInjectLeavesNonObjectAttributionAlone(t *testing.T) {
	home := t.TempDir()
	writeSettings(t, home, `{"attribution":false}`)
	if _, err := Inject(home, claudeAdapter(), model.PersonaNeutral); err != nil {
		t.Fatalf("Inject() error = %v", err)
	}
	if got := readSettings(t, home)["attribution"]; got != false {
		t.Fatalf("attribution = %#v, want the user's false untouched", got)
	}
}

func TestInjectAttributionIsIdempotent(t *testing.T) {
	home := t.TempDir()
	if _, err := Inject(home, claudeAdapter(), model.PersonaGentleman); err != nil {
		t.Fatalf("first Inject() error = %v", err)
	}
	path := filepath.Join(home, ".claude", "settings.json")
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := InjectForSync(home, claudeAdapter(), model.PersonaGentleman)
	if err != nil {
		t.Fatalf("second sync error = %v", err)
	}
	if second.Changed {
		t.Fatal("second sync changed = true, want false")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(first) {
		t.Fatalf("settings changed on the second sync:\nbefore %s\nafter %s", first, after)
	}
}

func TestAttributionOverlayNeverRewritesUnparseableSettings(t *testing.T) {
	if got := attributionOverlayJSON([]byte("{not json\n")); got != nil {
		t.Fatalf("attributionOverlayJSON(malformed) = %s, want nil", got)
	}
	if got := attributionOverlayJSON([]byte(`{"attribution":{"commit":"","pr":""}}`)); got != nil {
		t.Fatalf("attributionOverlayJSON(already blank) = %s, want nil", got)
	}
}

// The persona block carries only what the output style does not: the output
// style owns response length, questions and verification.
func TestPersonaBlocksDoNotRestateOutputStyleRules(t *testing.T) {
	banned := regexp.MustCompile(`(?i)response-length|minimum useful|option menus|one question|\bSTOP\b|never agree|persona voice|co-authored`)
	for _, path := range []string{"claude/persona-neutral-residual.md", "claude/persona-gentleman.md"} {
		t.Run(path, func(t *testing.T) {
			content := assets.MustRead(path)
			if hit := banned.FindString(content); hit != "" {
				t.Fatalf("%s restates a rule the output style or settings carry: %q", path, hit)
			}
			for _, want := range []string{"Conventional Commits", "## Expertise", "skill"} {
				if !strings.Contains(content, want) {
					t.Fatalf("%s missing %q", path, want)
				}
			}
		})
	}
	for _, path := range []string{"claude/output-style-neutral.md", "claude/output-style-gentleman.md"} {
		if !strings.Contains(assets.MustRead(path), "## Response Length Contract") {
			t.Fatalf("%s must keep carrying the response-length rules", path)
		}
	}
}
