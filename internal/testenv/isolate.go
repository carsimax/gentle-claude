// Package testenv provides hermeticity helpers for Go test binaries whose
// tests resolve config paths through environment variables that can point
// outside the test's temporary home.
package testenv

import "os"

// overrideEnvVars lists inherited overrides that can bypass a test's
// temporary home during path resolution:
//   - XDG_CONFIG_HOME (config resolution when homeDir is the OS home)
//   - HERMES_HOME (internal/system.HermesConfigDir when homeDir is the OS home)
//   - GENTLE_AI_HOME, GENTLE_AI_ENGRAM_BIN (isolated installs)
//   - CLAUDE_CODE_SESSION_ID, CLAUDE_PID (review session grant identity)
//
// Tests may explicitly set overrides after isolation to exercise resolution.
var overrideEnvVars = []string{
	"XDG_CONFIG_HOME",
	"HERMES_HOME",
	"GENTLE_AI_HOME",
	"GENTLE_AI_ENGRAM_BIN",
	// Claude Code exports its session identity to child processes; the review
	// session grant (consent/v4) keys on it, so a test run from inside Claude
	// Code would otherwise change the consent envelope under test.
	"CLAUDE_CODE_SESSION_ID",
	"CLAUDE_PID",
}

// Isolate unsets every known config-dir override environment
// variable for the current process. Call it from a package's TestMain,
// before m.Run(), so no test in that binary can read an ambient override
// that points outside the test's own temp home.
func Isolate() {
	for _, key := range overrideEnvVars {
		if err := os.Unsetenv(key); err != nil {
			panic("testenv.Isolate: unsetenv " + key + ": " + err.Error())
		}
	}
}
