package update

import (
	"errors"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/system"
)

func lookPathOnly(found ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		for _, candidate := range found {
			if candidate == name {
				return "/usr/local/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
}

func TestInstalledNameResolvesLegacyExecutable(t *testing.T) {
	claude := ToolInfo{Name: "gentle-claude"}
	tests := []struct {
		name  string
		tool  ToolInfo
		found []string
		want  string
	}{
		{"new binary installed", claude, []string{"gentle-claude"}, "gentle-claude"},
		{"both installed prefers the new name", claude, []string{"gentle-claude", "gentle-ai"}, "gentle-claude"},
		{"only the legacy gentle-ai binary is installed", claude, []string{"gentle-ai"}, "gentle-ai"},
		{"nothing installed keeps the new name", claude, nil, "gentle-claude"},
		{"other tools never fall back", ToolInfo{Name: "engram"}, []string{"gentle-ai"}, "engram"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := installedName(tc.tool, lookPathOnly(tc.found...)); got != tc.want {
				t.Fatalf("installedName = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestHomebrewOwnershipTargetsInstalledLegacyExecutable(t *testing.T) {
	originalLookPath, originalDetector := lookPath, homebrewOwnershipDetector
	t.Cleanup(func() { lookPath, homebrewOwnershipDetector = originalLookPath, originalDetector })
	lookPath = lookPathOnly("gentle-ai")
	var asked []string
	homebrewOwnershipDetector = func(name string) (HomebrewOwnership, error) {
		asked = append(asked, name)
		return HomebrewNone, nil
	}

	result := checkSingleTool(t.Context(), ToolInfo{Name: "gentle-claude", Owner: "Gentleman-Programming", Repo: "gentle-ai"}, "dev",
		system.PlatformProfile{OS: "darwin", PackageManager: "brew"})
	_ = result
	if len(asked) == 0 {
		t.Fatal("Homebrew ownership was never queried")
	}
	for _, name := range asked {
		if name != "gentle-ai" {
			t.Fatalf("Homebrew ownership asked for %v, want only the installed gentle-ai", asked)
		}
	}
}
