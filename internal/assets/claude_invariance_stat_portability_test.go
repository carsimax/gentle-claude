package assets

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

var invarianceModePattern = regexp.MustCompile(`^[0-7]{3,4}$`)

// invarianceModeLine returns the statement of scripts/claude-invariance-snapshot.sh
// that computes a file mode into $mode.
func invarianceModeLine(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "scripts", "claude-invariance-snapshot.sh"))
	if err != nil {
		t.Fatalf("read snapshot script: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "mode=") {
			return trimmed
		}
	}
	t.Fatal("no mode= statement found in the snapshot script")
	return ""
}

func runModeLine(t *testing.T, path, target string) string {
	t.Helper()
	cmd := exec.Command("bash", "-c", invarianceModeLine(t)+`; printf '%s' "$mode"`)
	cmd.Env = []string{"PATH=" + path, "p=" + target}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("mode statement failed: %v", err)
	}
	return string(out)
}

// TestInvarianceModeLineHandlesGNUStat proves the mode statement keeps only
// the file mode when stat is GNU: there `-f` means "filesystem status" and
// succeeds with unrelated output, so it must never be tried first.
func TestInvarianceModeLineHandlesGNUStat(t *testing.T) {
	dir := t.TempDir()
	stub := "#!/bin/sh\n" +
		"if [ \"$1\" = \"-c\" ]; then echo 644; exit 0; fi\n" +
		"if [ \"$1\" = \"-f\" ]; then echo '  File: x'; exit 0; fi\n" +
		"exit 2\n"
	if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	got := runModeLine(t, dir+":/usr/bin:/bin", "/dev/null")
	if !invarianceModePattern.MatchString(got) {
		t.Fatalf("mode = %q, want an octal mode", got)
	}
}

func TestInvarianceModeLineWithRealStat(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no POSIX mode bits to assert")
	}
	file := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(file, []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	got := runModeLine(t, "/usr/bin:/bin", file)
	if !invarianceModePattern.MatchString(got) || !strings.HasSuffix(got, "640") {
		t.Fatalf("mode = %q, want 640", got)
	}
}
