package upgrade

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/system"
	"github.com/carsimax/gentle-claude/v5/internal/update"
)

func stubLookPath(t *testing.T, found ...string) {
	t.Helper()
	original := lookPathFn
	t.Cleanup(func() { lookPathFn = original })
	lookPathFn = func(name string) (string, error) {
		for _, candidate := range found {
			if candidate == name {
				return "/usr/local/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
}

func TestInstalledNameAcceptsLegacyGentleAIExecutable(t *testing.T) {
	tool := update.ToolInfo{Name: "gentle-claude"}
	tests := []struct {
		name  string
		tool  update.ToolInfo
		found []string
		want  string
	}{
		{"gentle-claude installed", tool, []string{"gentle-claude"}, "gentle-claude"},
		{"both installed prefers gentle-claude", tool, []string{"gentle-claude", "gentle-ai"}, "gentle-claude"},
		{"only legacy gentle-ai installed", tool, []string{"gentle-ai"}, "gentle-ai"},
		{"nothing installed keeps gentle-claude", tool, nil, "gentle-claude"},
		{"other tools keep their own name", update.ToolInfo{Name: "engram"}, []string{"gentle-ai"}, "engram"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stubLookPath(t, tc.found...)
			if got := installedName(tc.tool); got != tc.want {
				t.Fatalf("installedName = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRunStrategyBrewUpgradesTheInstalledLegacyGentleAIFormula(t *testing.T) {
	stubLookPath(t, "gentle-ai")
	var asked []string
	originalDetector := homebrewOwnershipDetector
	t.Cleanup(func() { homebrewOwnershipDetector = originalDetector })
	homebrewOwnershipDetector = func(name string) (update.HomebrewOwnership, error) {
		asked = append(asked, name)
		return update.HomebrewFormula, nil
	}
	originalExec := execCommand
	t.Cleanup(func() { execCommand = originalExec })
	var upgraded []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "brew" && len(args) > 0 && args[0] == "upgrade" {
			upgraded = append([]string(nil), args[1:]...)
		}
		return mockCmd("echo", "ok")
	}

	result := update.UpdateResult{Tool: update.ToolInfo{Name: "gentle-claude", Owner: "Gentleman-Programming", Repo: "gentle-ai"}, LatestVersion: "5.0.0"}
	if _, err := runStrategy(context.Background(), result, system.PlatformProfile{OS: "darwin", PackageManager: "brew"}); err != nil {
		t.Fatalf("runStrategy: %v", err)
	}
	if len(asked) == 0 {
		t.Fatal("Homebrew ownership was never queried")
	}
	for _, name := range asked {
		if name != "gentle-ai" {
			t.Fatalf("Homebrew ownership asked for %v, want only the installed gentle-ai", asked)
		}
	}
	if len(upgraded) != 2 || upgraded[0] != "--formula" || upgraded[1] != "gentle-ai" {
		t.Fatalf("brew upgrade args = %v, want [--formula gentle-ai]", upgraded)
	}
}

func TestEffectiveMethodUsesBrewForInstalledLegacyGentleAIFormula(t *testing.T) {
	stubLookPath(t, "gentle-ai")
	original := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = original })
	homebrewPackageInstalled = func(name string) bool { return name == "gentle-ai" }

	tool := update.ToolInfo{Name: "gentle-claude", InstallMethod: update.InstallBinary}
	if got := effectiveMethod(tool, system.PlatformProfile{OS: "darwin", PackageManager: "brew"}); got != update.InstallBrew {
		t.Fatalf("effectiveMethod = %q, want %q", got, update.InstallBrew)
	}
}

func TestArchiveNameFollowsGoReleaserProjectName(t *testing.T) {
	config, err := os.ReadFile(filepath.Join("..", "..", "..", ".goreleaser.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`(?m)^project_name:\s*(\S+)\s*$`).FindSubmatch(config)
	if match == nil {
		t.Fatal(".goreleaser.yaml has no project_name")
	}
	got := resolveArchiveName("gentle-ai", "5.0.0", "linux", "amd64")
	want := string(match[1]) + "_5.0.0_linux_amd64.tar.gz"
	if got != want {
		t.Fatalf("resolveArchiveName = %q, want the GoReleaser archive name %q", got, want)
	}
	if !strings.Contains(string(config), "name_template: \"{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}\"") {
		t.Fatal("GoReleaser archive name template changed; update resolveArchiveName")
	}
	if other := resolveArchiveName("engram", "1.0.0", "linux", "amd64"); other != "engram_1.0.0_linux_amd64.tar.gz" {
		t.Fatalf("other tools must keep their repository prefix, got %q", other)
	}
}
