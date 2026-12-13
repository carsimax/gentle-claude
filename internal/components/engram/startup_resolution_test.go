package engram

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Startup project-resolution contract (#1903, slimmed by S9). These are
// structural checks on rendered and injected protocol text: they prove what
// every surface tells the model before its first project-scoped memory read,
// not that a model executes the calls in that order. The detailed branch
// handling (workspace check, ambiguity re-resolution) is carried by the
// `mem_current_project` tool result and the Engram MCP server instructions.
var startupResolutionContract = []deliveryGuaranteeInvariant{
	{"resolve-before-first-read", "call `mem_current_project` before the first memory read"},
	{"never-invent-or-guess", "never invent or guess a project"},
	{"ambiguous-asks-the-user", "on `ambiguous_project`, ask the user to choose one of `available_projects`"},
}

func missingStartupResolution(content string, contract []deliveryGuaranteeInvariant) []string {
	normalized := normalizeForSemanticMatch(content)
	missing := make([]string, 0)
	for _, inv := range contract {
		if !strings.Contains(normalized, normalizeForSemanticMatch(inv.phrase)) {
			missing = append(missing, inv.name)
		}
	}
	return missing
}

func injectedPrompt(t *testing.T, path string, inject func(home string) error) string {
	t.Helper()
	home := t.TempDir()
	if err := inject(home); err != nil {
		t.Fatalf("inject error = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(home, path))
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", path, err)
	}
	return string(data)
}

func TestStartupProjectResolution_RenderedAndInjectedSurfaces(t *testing.T) {
	injectClaude := func(version string) func(string) error {
		return func(home string) error {
			_, err := InjectWithOptions(home, claudeAdapter(), InjectOptions{Version: version})
			return err
		}
	}

	surfaces := []struct {
		name    string
		content string
	}{
		{"full", protocolFull()},
		{"slim", protocolSlim()},
		{"injected claude slim", injectedPrompt(t, ".claude/CLAUDE.md", injectClaude("1.18.0"))},
		{"injected claude below floor", injectedPrompt(t, ".claude/CLAUDE.md", injectClaude(""))},
	}

	for _, s := range surfaces {
		for _, missing := range missingStartupResolution(s.content, startupResolutionContract) {
			t.Errorf("surface %q violates startup project-resolution invariant %q", s.name, missing)
		}
	}
}

func TestStartupProjectResolution_DetectorRejectsWeakenedBranches(t *testing.T) {
	tests := []struct{ name, positive, weakened string }{
		{"ambiguous guess", "ask the user to choose one of `available_projects`", "pick the most likely of `available_projects`"},
		{"invented project", "never invent or guess a project", "invent a project when none resolves"},
		{"read before resolving", "call `mem_current_project` before the first memory read", "call `mem_current_project` after the first memory read"},
	}
	for _, tt := range tests {
		for name, content := range map[string]string{"full": protocolFull(), "slim": protocolSlim()} {
			t.Run(name+" "+tt.name, func(t *testing.T) {
				normalized := normalizeForSemanticMatch(content)
				mutated := strings.Replace(normalized, normalizeForSemanticMatch(tt.positive), normalizeForSemanticMatch(tt.weakened), 1)
				if mutated == normalized {
					t.Fatalf("positive branch %q not found", tt.positive)
				}
				if len(missingStartupResolution(mutated, startupResolutionContract)) == 0 {
					t.Fatal("weakened startup branch was incorrectly accepted")
				}
			})
		}
	}
}
