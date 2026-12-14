package cli

import (
	"strings"

	"github.com/carsimax/gentle-claude/v5/internal/reviewtransaction"
)

// ExecutableName is the name the CLI prints for its own executable. The
// definition lives in reviewtransaction so every package shares one constant.
const ExecutableName = reviewtransaction.ExecutableName

// LegacyExecutableName is the alias binary's name, still accepted on input.
const LegacyExecutableName = reviewtransaction.LegacyExecutableName

// IsExecutableName reports whether name is the executable name or its alias.
func IsExecutableName(name string) bool { return reviewtransaction.IsExecutableName(name) }

// trimExecutableCommandPrefix strips "<tool> <rest-prefix>" from command when
// <tool> is either accepted executable name, returning what follows it.
func trimExecutableCommandPrefix(command, restPrefix string) (string, bool) {
	for _, tool := range []string{ExecutableName, LegacyExecutableName} {
		if rest, ok := strings.CutPrefix(command, tool+" "+restPrefix); ok {
			return rest, true
		}
	}
	return "", false
}

// hasExecutableCommandPrefix reports whether command starts with
// "<tool> <rest-prefix>" for either accepted executable name.
func hasExecutableCommandPrefix(command, restPrefix string) bool {
	_, ok := trimExecutableCommandPrefix(command, restPrefix)
	return ok
}
