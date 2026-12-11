package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMain re-executes the test binary as the real CLI when GENTLE_AI_TEST_AS_MAIN is set.
func TestMain(m *testing.M) {
	if os.Getenv("GENTLE_AI_TEST_AS_MAIN") == "1" {
		args := []string{os.Args[0]}
		if raw := os.Getenv("GENTLE_AI_TEST_ARGS"); raw != "" {
			args = append(args, strings.Split(raw, " ")...)
		}
		os.Args = args
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestMainExitsWithCodeOneOnError(t *testing.T) {
	for _, args := range []string{"bogus-cmd", "review bogus"} {
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(),
			"GENTLE_AI_TEST_AS_MAIN=1",
			"GENTLE_AI_TEST_ARGS="+args,
			"HOME="+t.TempDir(),
		)
		out, err := cmd.CombinedOutput()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("%q: err = %v, want exit error; output: %s", args, err, out)
		}
		if exitErr.ExitCode() != 1 {
			t.Fatalf("%q: exit code = %d, want 1; output: %s", args, exitErr.ExitCode(), out)
		}
		if !strings.Contains(string(out), "Error:") {
			t.Fatalf("%q: output lacks the Error: prefix: %s", args, out)
		}
	}
}
