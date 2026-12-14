package cli

import (
	"strings"
	"testing"
)

func TestExecutableNameIsGentleClaude(t *testing.T) {
	if ExecutableName != "gentle-claude" {
		t.Fatalf("ExecutableName = %q, want gentle-claude", ExecutableName)
	}
	if LegacyExecutableName != "gentle-ai" {
		t.Fatalf("LegacyExecutableName = %q, want gentle-ai", LegacyExecutableName)
	}
}

func TestTransitionCommandLineUsesGentleClaude(t *testing.T) {
	command := reviewTransitionCommandLine("review.start", nil)
	if command == "" {
		t.Fatal("review.start must resolve to a command line")
	}
	if !strings.HasPrefix(command, "gentle-claude review ") {
		t.Fatalf("next-transition command = %q, want the gentle-claude prefix", command)
	}
	if strings.Contains(command, "gentle-ai") {
		t.Fatalf("next-transition command = %q must not print the legacy executable name", command)
	}
}

func TestStopHookReasonTextUsesGentleClaude(t *testing.T) {
	text := reviewStopHookReasonText("target-1", "/repo", "claude-code", ExecutableName+" review start --contract x")
	if !strings.Contains(text, "Run: gentle-claude review status --cwd /repo ") {
		t.Fatalf("stop-hook text must print the gentle-claude status command, got:\n%s", text)
	}
	if strings.Contains(text, "gentle-ai review") {
		t.Fatalf("stop-hook text must not print the legacy executable name, got:\n%s", text)
	}
}

func TestExecutableNameAcceptsBothNames(t *testing.T) {
	for _, name := range []string{"gentle-claude", "gentle-ai"} {
		if !IsExecutableName(name) {
			t.Errorf("IsExecutableName(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"", "gentle", "gentle-claude2", "other"} {
		if IsExecutableName(name) {
			t.Errorf("IsExecutableName(%q) = true, want false", name)
		}
	}
}

func TestStripExecutableCommandPrefixAcceptsBothNames(t *testing.T) {
	for _, tool := range []string{"gentle-claude", "gentle-ai"} {
		rest, ok := trimExecutableCommandPrefix(tool+" review start --x", "review start ")
		if !ok || rest != "--x" {
			t.Errorf("%s: trimExecutableCommandPrefix = %q, %v; want --x, true", tool, rest, ok)
		}
	}
	if _, ok := trimExecutableCommandPrefix("other review start --x", "review start "); ok {
		t.Error("an unknown tool name must not be accepted")
	}
}

func TestConsentInvocationValidationAcceptsBothNames(t *testing.T) {
	for _, tool := range []string{"gentle-claude", "gentle-ai"} {
		if !hasExecutableCommandPrefix(tool+" review start --contract c", "review start ") {
			t.Errorf("%s review start must be accepted", tool)
		}
	}
}

func TestReviewModeCommandsByVerbAcceptsBothNames(t *testing.T) {
	commands := []string{"`gentle-claude review mode enable --scope=x`", "`gentle-ai review mode enable --scope=y`", "`gentle-claude review mode disable`"}
	got := reviewModeCommandsByVerb(commands, "enable")
	if len(got) != 2 {
		t.Fatalf("reviewModeCommandsByVerb = %v, want both enable commands", got)
	}
}
