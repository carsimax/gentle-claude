package reviewtransaction

// ExecutableName is the name this product prints for its own executable in
// every command line, usage line, hint, and next-transition command. It is the
// single source the cli and app packages reuse.
//
// It is NOT an internal identifier: schema IDs (gentle-ai.*/vN), the
// ~/.gentle-ai state root, the <git-common-dir>/gentle-ai store directory,
// managed markers, and GENTLE_AI_* variables keep their historical gentle-ai
// spelling because renaming them would orphan existing installs and stores.
const ExecutableName = "gentle-claude"

// LegacyExecutableName is the former executable name. The alias binary keeps
// it, so every parser of a printed command accepts both names.
const LegacyExecutableName = "gentle-ai"

// IsExecutableName reports whether name is the executable name or its alias.
func IsExecutableName(name string) bool {
	return name == ExecutableName || name == LegacyExecutableName
}
