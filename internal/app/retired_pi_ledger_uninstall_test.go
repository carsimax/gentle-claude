package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/app"
)

// installClaudeSkillsWithPiLedger installs the skills component into a fake
// HOME and then plants the review ledger contract older releases installed
// under skills/_shared, with the given bytes.
func installClaudeSkillsWithPiLedger(t *testing.T, content []byte) (home, pi string) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir reads USERPROFILE on Windows
	t.Setenv("GENTLE_AI_HOME", filepath.Join(home, ".gentle-ai"))
	var out bytes.Buffer
	if err := app.RunArgs([]string{"install", "--agent", "claude-code", "--components", "skills"}, &out); err != nil {
		t.Fatalf("install: %v\n%s", err, out.String())
	}
	pi = filepath.Join(home, ".claude", "skills", "_shared", "review-ledger-contract-pi.md")
	if err := os.WriteFile(pi, content, 0o644); err != nil {
		t.Fatal(err)
	}
	return home, pi
}

// retiredPiLedgerFixtures are the release versions of the ledger contract,
// taken from `git show <tag>:internal/assets/skills/_shared/review-ledger-contract-pi.md`.
var retiredPiLedgerFixtures = map[string]string{
	"v2.6.0": "review-ledger-contract-pi.v2.6.0.md",
	"v2.7.0": "review-ledger-contract-pi.v2.7.0.md",
	"v3.4.0": "review-ledger-contract-pi.v3.4.0.md",
	"v4.1.0": "review-ledger-contract-pi.v4.1.0.md",
	"v4.5.0": "review-ledger-contract-pi.v4.5.0.md",
	"v4.6.0": "review-ledger-contract-pi.v4.6.0.md",
	"v5.0.0": "review-ledger-contract-pi.v5.0.0.md",
	"v5.2.0": "review-ledger-contract-pi.md",
}

func TestUninstallRemovesRetiredPiLedgerLeftByOldClaudeInstall(t *testing.T) {
	for tag, name := range retiredPiLedgerFixtures {
		t.Run(tag, func(t *testing.T) {
			legacy, err := os.ReadFile(filepath.Join("testdata", "retired", name))
			if err != nil {
				t.Fatal(err)
			}
			removesRetiredPiLedger(t, legacy)
		})
	}
}

func removesRetiredPiLedger(t *testing.T, legacy []byte) {
	t.Helper()
	home, pi := installClaudeSkillsWithPiLedger(t, legacy)
	var out bytes.Buffer
	if err := app.RunArgs([]string{"uninstall", "--agent", "claude-code", "-y"}, &out); err != nil {
		t.Fatalf("uninstall: %v\n%s", err, out.String())
	}
	if _, err := os.Stat(pi); !os.IsNotExist(err) {
		t.Fatalf("retired Pi ledger left behind (stat err=%v)\n%s", err, out.String())
	}
	if strings.Contains(out.String(), "skills/_shared (directory still contains non-managed files)") {
		t.Fatalf("uninstall reports _shared as non-managed:\n%s", out.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "_shared")); !os.IsNotExist(err) {
		t.Fatalf("_shared directory left behind (stat err=%v)", err)
	}
}

func TestUninstallKeepsUserModifiedRetiredPiLedger(t *testing.T) {
	legacy, err := os.ReadFile(filepath.Join("testdata", "retired", "review-ledger-contract-pi.md"))
	if err != nil {
		t.Fatal(err)
	}
	edited := append(append([]byte(nil), legacy...), []byte("\nmy own notes\n")...)
	_, pi := installClaudeSkillsWithPiLedger(t, edited)
	var out bytes.Buffer
	if err := app.RunArgs([]string{"uninstall", "--agent", "claude-code", "-y"}, &out); err != nil {
		t.Fatalf("uninstall: %v\n%s", err, out.String())
	}
	got, err := os.ReadFile(pi)
	if err != nil {
		t.Fatalf("user-modified ledger was removed: %v\n%s", err, out.String())
	}
	if !bytes.Equal(got, edited) {
		t.Fatal("user-modified ledger bytes changed")
	}
}
