package agentguidance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// legacyFullDelegationSection is the text a pre-removal install appended to
// the managed routing section.
const legacyFullDelegationSection = "\n\n### Orchestrator workflow mode: full delegation\n\n" +
	"You are a COORDINATOR in full delegation mode: you never implement. Every authorized mutation goes to a bounded `gentle-ai-worker` agent.\n\n" +
	"Switch modes with `gentle-claude sync --orchestrator-mode organic|full-delegation`; the change applies to new sessions."

func TestInjectRoutingDropsLegacyFullDelegationSectionOnResync(t *testing.T) {
	home := t.TempDir()
	if _, err := InjectRoutingWithOptions(home, model.AgentClaudeCode, RoutingOptions{}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	organic := readFile(t, path)
	if strings.Contains(strings.ToLower(organic), "full delegation") {
		t.Fatal("the rendered routing must not mention full delegation")
	}

	closeMarker := managedCloseMarker(RoutingSectionID)
	legacy := strings.Replace(organic, closeMarker, strings.TrimLeft(legacyFullDelegationSection, "\n")+"\n"+closeMarker, 1)
	if legacy == organic {
		t.Fatal("routing close marker not found")
	}
	legacy = "# My notes\n\n" + legacy + "\nTail the user wrote.\n"
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := InjectRoutingWithOptions(home, model.AgentClaudeCode, RoutingOptions{}); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, path)
	if strings.Contains(strings.ToLower(got), "full delegation") || strings.Contains(got, "COORDINATOR") {
		t.Fatal("resync must drop the stale full delegation section")
	}
	if want := "# My notes\n\n" + organic + "\nTail the user wrote.\n"; got != want {
		t.Fatalf("resync must restore the organic render and keep user text byte for byte\ngot:\n%s", got)
	}
	if strings.Count(got, managedOpenMarker(RoutingSectionID)) != 1 {
		t.Fatal("routing section must not be duplicated")
	}
}
