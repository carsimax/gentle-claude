package reviewassets_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/assets"
	"github.com/carsimax/gentle-claude/v5/internal/components/reviewassets"
	"github.com/carsimax/gentle-claude/v5/internal/managedownership"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

const omitClaudeMdKey = "omitClaudeMd: true"

var omitClaudeMdAgents = []string{
	"gentle-ai-explore.md", "gentle-ai-verify.md", "jd-judge-a.md", "jd-judge-b.md",
	"review-risk.md", "review-resilience.md", "review-readability.md",
	"review-reliability.md", "review-refuter.md",
}

var keepClaudeMdAgents = []string{"gentle-ai-worker.md", "jd-fix-agent.md"}

func frontmatterOf(t *testing.T, name, content string) string {
	t.Helper()
	end := strings.Index(content, "\n---\n")
	if !strings.HasPrefix(content, "---\n") || end < 0 {
		t.Fatalf("%s frontmatter malformed:\n%s", name, content)
	}
	return content[:end]
}

func installClaudeAgents(t *testing.T, opts reviewassets.InstallOptions) (string, agents.Adapter) {
	t.Helper()
	adapter, err := agents.NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	if _, err := reviewassets.InstallNativeAgents(home, adapter, opts); err != nil {
		t.Fatal(err)
	}
	return home, adapter
}

// Read-only Claude agents take everything from the delegation prompt, so they
// skip CLAUDE.md; the writers keep loading it.
func TestClaudeReadOnlyAgentsOmitClaudeMd(t *testing.T) {
	home, adapter := installClaudeAgents(t, reviewassets.InstallOptions{})
	dir := adapter.SubAgentsDir(home)
	for _, name := range omitClaudeMdAgents {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("%s not installed: %v", name, err)
		}
		if fm := frontmatterOf(t, name, string(raw)); !strings.Contains(fm+"\n", "\n"+omitClaudeMdKey+"\n") {
			t.Errorf("%s frontmatter lacks %q:\n%s", name, omitClaudeMdKey, fm)
		}
	}
	for _, name := range keepClaudeMdAgents {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("%s not installed: %v", name, err)
		}
		if strings.Contains(string(raw), "omitClaudeMd") {
			t.Errorf("%s must keep loading CLAUDE.md", name)
		}
	}
}

// The model and effort picker choices are rendered into the template, so the
// key survives every assignment and stays inside the frontmatter.
func TestClaudeOmitClaudeMdSurvivesPickerAssignments(t *testing.T) {
	for _, effort := range []model.ClaudeEffort{model.ClaudeEffortDefault, model.ClaudeEffortHigh} {
		home, adapter := installClaudeAgents(t, reviewassets.InstallOptions{ClaudePhaseAssignments: map[string]model.ClaudePhaseAssignment{
			"default":      {Model: model.ClaudeModelOpus, Effort: effort},
			"odd-explorer": {Model: model.ClaudeModelHaiku, Effort: effort},
			"odd-verify":   {Model: model.ClaudeModelSonnet, Effort: effort},
		}})
		for _, name := range omitClaudeMdAgents {
			raw, _ := os.ReadFile(filepath.Join(adapter.SubAgentsDir(home), name))
			fm := frontmatterOf(t, name, string(raw))
			if !strings.Contains(fm+"\n", "\n"+omitClaudeMdKey+"\n") {
				t.Errorf("%s lost %q with effort %q:\n%s", name, omitClaudeMdKey, effort, fm)
			}
			if strings.Contains(string(raw), "{{") {
				t.Errorf("%s has an unresolved placeholder", name)
			}
		}
	}
}

// A previously installed older copy that the ownership ledger still records is
// refreshed in place; one the user edited is left alone.
func TestClaudeOmitClaudeMdRefreshesOwnedOlderInstall(t *testing.T) {
	home, adapter := installClaudeAgents(t, reviewassets.InstallOptions{})
	dir := adapter.SubAgentsDir(home)
	path := filepath.Join(dir, "review-risk.md")
	current, _ := os.ReadFile(path)
	older := strings.Replace(string(current), omitClaudeMdKey+"\n", "", 1)
	if older == string(current) {
		t.Fatal("review-risk.md carries no omitClaudeMd key to strip")
	}
	ledgerFile := filepath.Join(dir, reviewassets.OwnershipLedgerFilename)
	raw, err := os.ReadFile(ledgerFile)
	if err != nil {
		t.Fatal(err)
	}
	var ledger map[string]any
	if err := json.Unmarshal(raw, &ledger); err != nil {
		t.Fatal(err)
	}
	ledger["files"].(map[string]any)["review-risk.md"] = managedownership.Hash([]byte(older))
	encoded, _ := json.Marshal(ledger)
	if err := os.WriteFile(ledgerFile, encoded, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(older), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := reviewassets.InstallNativeAgents(home, adapter, reviewassets.InstallOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Skipped) != 0 {
		t.Fatalf("owned older install was skipped: %v", res.Skipped)
	}
	if got, _ := os.ReadFile(path); string(got) != string(current) {
		t.Fatal("owned older install was not refreshed to the shipped bytes")
	}

	// User-edited bytes (hash differs from the ledger) are never overwritten.
	edited := string(current) + "\nuser note\n"
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := reviewassets.InstallNativeAgents(home, adapter, reviewassets.InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != edited {
		t.Fatal("user-edited agent was overwritten")
	}
}

// No other runtime's embedded asset gains the Claude-only key.
func TestOmitClaudeMdIsClaudeAgentsOnly(t *testing.T) {
	err := fs.WalkDir(assets.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if strings.HasPrefix(path, "claude/agents/") {
			return nil
		}
		data, rerr := fs.ReadFile(assets.FS, path)
		if rerr != nil {
			return rerr
		}
		if strings.Contains(string(data), "omitClaudeMd") {
			t.Errorf("%s must not carry omitClaudeMd", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// With CLAUDE.md skipped, the four agents that can read files are told to load
// the repository conventions themselves; the tool-free review agents are not.
func TestClaudeFileReadingAgentsReadProjectConventions(t *testing.T) {
	home, adapter := installClaudeAgents(t, reviewassets.InstallOptions{})
	dir := adapter.SubAgentsDir(home)
	withInstruction := []string{"gentle-ai-explore.md", "gentle-ai-verify.md", "jd-judge-a.md", "jd-judge-b.md"}
	isWith := map[string]bool{}
	for _, name := range withInstruction {
		isWith[name] = true
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		body := string(raw)
		if !strings.Contains(body, "project conventions") || !strings.Contains(body, "`CLAUDE.md`") || !strings.Contains(body, "`AGENTS.md`") {
			t.Errorf("%s lacks the project-conventions instruction naming CLAUDE.md and AGENTS.md", name)
		}
	}
	for _, name := range omitClaudeMdAgents {
		if isWith[name] {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "project conventions") || strings.Contains(string(raw), "CLAUDE.md") {
			t.Errorf("%s is tool-free and must not carry the project-conventions instruction", name)
		}
	}
}
