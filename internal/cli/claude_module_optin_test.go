package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/carsimax/gentle-claude/v5/internal/system"
)

// --claude-orchestrator-modules used to install the orchestrator as a core plus
// on-demand modules. The orchestrator is now one minimal block, so the flag is
// kept for existing scripts as a deprecated no-op that warns once on stderr.

const claudeModulesFlag = "--claude-orchestrator-modules"

func claudeInstallArgs(extra ...string) []string {
	return append([]string{"--agent", "claude-code", "--components", "persona"}, extra...)
}

// captureModulesNotice swaps the writer the deprecation notice goes to.
func captureModulesNotice(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	original := orchestratorModeNoticeWriter
	orchestratorModeNoticeWriter = &buf
	t.Cleanup(func() { orchestratorModeNoticeWriter = original })
	return &buf
}

func TestClaudeModuleFlagIsMarkedDeprecatedInInstallHelp(t *testing.T) {
	var help strings.Builder
	PrintInstallHelp(&help)
	text := help.String()
	idx := strings.Index(text, claudeModulesFlag)
	if idx < 0 {
		t.Fatalf("install help does not list %s", claudeModulesFlag)
	}
	line := text[idx:]
	if end := strings.Index(line, "\n  --"); end >= 0 {
		line = line[:end]
	}
	if !strings.Contains(line, "Deprecated and ignored") {
		t.Errorf("install help line for %s does not say it is deprecated and ignored:\n%s", claudeModulesFlag, line)
	}
}

func TestClaudeModuleFlagWarnsOnceAndIsANoOp(t *testing.T) {
	notice := captureModulesNotice(t)
	if _, err := ParseInstallFlags(claudeInstallArgs(claudeModulesFlag)); err != nil {
		t.Fatalf("ParseInstallFlags(%s) error = %v", claudeModulesFlag, err)
	}
	if got := notice.String(); got != claudeOrchestratorModulesNotice+"\n" {
		t.Fatalf("notice = %q, want the deprecation notice exactly once", got)
	}

	notice.Reset()
	if _, err := ParseInstallFlags(claudeInstallArgs()); err != nil || notice.Len() != 0 {
		t.Fatalf("a run without the flag warned: %q, %v", notice.String(), err)
	}

	// The flag changes nothing: the same install with and without it writes the
	// same files.
	trees := make([]map[string]string, 0, 2)
	for _, extra := range [][]string{nil, {claudeModulesFlag}} {
		home := installTestHome(t)
		args := claudeInstallArgs(extra...)
		if _, err := RunInstall(args, system.DetectionResult{}); err != nil {
			t.Fatalf("RunInstall(%v) error = %v", args, err)
		}
		// Only the Claude config tree: state and backups carry timestamps.
		claude := map[string]string{}
		for path, entry := range snapshotTree(t, home) {
			if strings.HasPrefix(path, ".claude") {
				claude[path] = entry
			}
		}
		trees = append(trees, claude)
	}
	if len(trees[0]) == 0 {
		t.Fatal("the install wrote nothing; the comparison proves nothing")
	}
	for path, want := range trees[0] {
		if got, ok := trees[1][path]; !ok || got != want {
			t.Errorf("%s differs with the deprecated flag", path)
		}
	}
	if len(trees[0]) != len(trees[1]) {
		t.Errorf("the deprecated flag changed the number of written files: %d != %d", len(trees[0]), len(trees[1]))
	}
}
