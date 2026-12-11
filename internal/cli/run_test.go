package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

func assertOpenCodeComponentSelectedOnly(t *testing.T, selected, decoy string, before []byte, component model.ComponentID) {
	t.Helper()
	data, err := os.ReadFile(selected)
	if err != nil || bytes.Equal(data, before) || !bytes.Contains(data, []byte("// project settings")) || !bytes.Contains(data, []byte(`"user":true`)) {
		t.Fatalf("%s selected settings = %s, %v", component, data, err)
	}
	data, err = os.ReadFile(decoy)
	if err != nil || string(data) != `{"theme":"user-owned"}` {
		t.Fatalf("%s changed decoy settings: %s, %v", component, data, err)
	}
}

// stubEngramLookPath resolves engram to a path that is never executed, with
// engram setup disabled, so the Engram component only merges its settings.
func stubEngramLookPath(t *testing.T, home string) {
	t.Helper()
	t.Setenv("GENTLE_AI_ENGRAM_SETUP_MODE", "off")
	originalLookPath := cmdLookPath
	cmdLookPath = func(name string) (string, error) {
		if name == "engram" {
			return filepath.Join(home, "test-engram-not-executed"), nil
		}
		return originalLookPath(name)
	}
	t.Cleanup(func() { cmdLookPath = originalLookPath })
}

type failAfterOpenCodeSettingsStep struct {
	selected string
	before   []byte
	cause    error
}

func (s failAfterOpenCodeSettingsStep) ID() string { return "test:fail-after-settings" }
func (s failAfterOpenCodeSettingsStep) Run() error {
	data, err := os.ReadFile(s.selected)
	if err != nil || bytes.Equal(data, s.before) {
		return errors.New("selected settings were not written before failure")
	}
	return s.cause
}

type failAfterThemeStep struct {
	selected string
	observed *bool
	cause    error
}

func (s failAfterThemeStep) ID() string { return "test:fail-after-theme" }
func (s failAfterThemeStep) Run() error {
	data, err := os.ReadFile(s.selected)
	if err != nil || !bytes.Contains(data, []byte(`"theme":"gentleman"`)) {
		return errors.New("theme write was not observed before failure")
	}
	*s.observed = true
	return s.cause
}

func assertThemeSelectedOnly(t *testing.T, selected, decoy string) {
	t.Helper()
	data, err := os.ReadFile(selected)
	if err != nil || !bytes.Contains(data, []byte(`"theme":"gentleman"`)) || !bytes.Contains(data, []byte(`"user":true`)) || !bytes.Contains(data, []byte("// project settings")) {
		t.Fatalf("selected JSONC theme not installed: %s, %v", data, err)
	}
	data, err = os.ReadFile(decoy)
	if err != nil || string(data) != `{"theme":"user-owned"}` {
		t.Fatalf("decoy JSON changed: %s, %v", data, err)
	}
}

func fmtRollbackCase(flow string, existing bool, edit string) string {
	if existing {
		return flow + "/existing/" + edit
	}
	return flow + "/fresh/" + edit
}

// setOpenCodeTestHome keeps XDG resolution bound to the test home on Windows,
// where os.UserHomeDir reads USERPROFILE rather than HOME.
func setOpenCodeTestHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
	}
}
