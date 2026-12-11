package cli

import "github.com/carsimax/gentle-claude/v5/internal/statecoord"

func withInstallStateLock(homeDir string, operation func() error) error {
	return statecoord.WithLock(homeDir, operation)
}
