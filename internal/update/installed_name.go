package update

// LegacyExecutableName is the pre-rename name of the gentle-claude executable.
// Installs made before the rename, and the compatibility alias shipped next to
// gentle-claude, still use it.
const LegacyExecutableName = "gentle-ai"

// installedName returns the name under which tool is currently installed.
// gentle-claude prefers its own name; when only the legacy gentle-ai binary is
// on PATH, that name is returned so ownership and upgrade decisions target the
// executable the user actually runs. Every other tool keeps its own name.
func installedName(tool ToolInfo, resolve func(string) (string, error)) string {
	if tool.Name != "gentle-claude" {
		return tool.Name
	}
	if _, err := resolve(tool.Name); err == nil {
		return tool.Name
	}
	if _, err := resolve(LegacyExecutableName); err == nil {
		return LegacyExecutableName
	}
	return tool.Name
}

// InstalledExecutableName reports the executable name that tool is installed
// under on this machine (see installedName).
func InstalledExecutableName(tool ToolInfo) string {
	return installedName(tool, lookPath)
}
