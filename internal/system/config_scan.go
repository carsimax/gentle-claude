package system

import (
	"os"
	"path/filepath"
)

// ConfigState records the filesystem presence of an agent's global config directory.
// Exists=false for an absent directory.
// This contract is consumed by the TUI detection screen and install/validate flows.
type ConfigState struct {
	Agent       string
	Path        string
	Exists      bool
	IsDirectory bool
}

// knownAgentConfigDirs enumerates the per-agent config roots used by ScanConfigs
// for presence scanning as (agentID, path) pairs. This is a compatibility shim
// that mirrors the adapter registry's set without importing the agents package
// (which would create an import cycle: system ← agents ← system).
//
// The Claude-only fork has a single entry, mirroring Adapter.GlobalConfigDir().
func knownAgentConfigDirs(homeDir string) []ConfigState {
	return []ConfigState{
		{Agent: "claude-code", Path: filepath.Join(homeDir, ".claude")},
	}
}

// ScanConfigs returns the presence state of the managed agent's global
// configuration directory.
func ScanConfigs(homeDir string) []ConfigState {
	states := knownAgentConfigDirs(homeDir)

	for idx := range states {
		info, err := os.Stat(states[idx].Path)
		if err != nil {
			continue
		}

		states[idx].Exists = true
		states[idx].IsDirectory = info.IsDir()
	}

	return states
}
