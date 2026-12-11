package upgrade

import "github.com/carsimax/gentle-claude/v5/internal/update"

// installedName returns the executable name tool is installed under: its own
// name, or the legacy gentle-ai name when only that executable is on PATH.
func installedName(tool update.ToolInfo) string {
	if tool.Name != "gentle-claude" {
		return tool.Name
	}
	if _, err := lookPathFn(tool.Name); err == nil {
		return tool.Name
	}
	if _, err := lookPathFn(update.LegacyExecutableName); err == nil {
		return update.LegacyExecutableName
	}
	return tool.Name
}
