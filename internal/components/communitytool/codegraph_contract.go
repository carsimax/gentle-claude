package communitytool

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/gentleman-programming/gentle-ai/v5/internal/agents"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

const codeGraphUpstreamVersion = "1.4.1"

type codeGraphStrategy string

const (
	codeGraphNative   codeGraphStrategy = "native"
	codeGraphExcluded codeGraphStrategy = "excluded"
)

type codeGraphCompatibility struct {
	Agent         model.AgentID
	Strategy      codeGraphStrategy
	Target        string
	OwnedPaths    func(string, agents.Adapter) []string
	Postcondition func(string, agents.Adapter) (string, bool)
}

// codeGraphCompatibilityTable holds the single supported runtime: Claude Code.
var codeGraphCompatibilityTable = map[model.AgentID]codeGraphCompatibility{
	model.AgentClaudeCode: nativeCompatibility(model.AgentClaudeCode, "claude"),
}

func nativeCompatibility(id model.AgentID, target string) codeGraphCompatibility {
	return codeGraphCompatibility{Agent: id, Strategy: codeGraphNative, Target: target, OwnedPaths: codeGraphOwnedPaths, Postcondition: codeGraphPostcondition}
}

func codeGraphCompatibilityFor(id model.AgentID) (codeGraphCompatibility, bool) {
	compatibility, ok := codeGraphCompatibilityTable[id]
	return compatibility, ok
}

func isCodeGraphCompatibleAgent(id model.AgentID) bool {
	compatibility, ok := codeGraphCompatibilityFor(id)
	return ok && compatibility.Strategy != codeGraphExcluded
}

func codeGraphOwnedPaths(homeDir string, adapter agents.Adapter) []string {
	paths := codeGraphToolWiringPaths(homeDir, adapter)
	if adapter.SupportsSystemPrompt() {
		paths = append(paths, adapter.SystemPromptFile(homeDir))
	}
	return paths
}

func codeGraphPostcondition(homeDir string, adapter agents.Adapter) (string, bool) {
	return hasCodeGraphToolWiring(homeDir, adapter)
}

func codeGraphToolWiringPaths(homeDir string, adapter agents.Adapter) []string {
	if adapter.Agent() == model.AgentClaudeCode {
		return []string{filepath.Join(homeDir, ".claude.json")}
	}
	return nil
}

func hasCodeGraphToolWiring(homeDir string, adapter agents.Adapter) (string, bool) {
	if adapter.Agent() != model.AgentClaudeCode {
		return "", false
	}
	path := filepath.Join(homeDir, ".claude.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return path, hasCanonicalCodeGraphServer(data)
}

func hasCanonicalCodeGraphServer(data []byte) bool {
	var config struct {
		MCPServers map[string]json.RawMessage `json:"mcpServers"`
	}
	if json.Unmarshal(data, &config) != nil {
		return false
	}
	var server struct {
		Command string `json:"command"`
	}
	raw, ok := config.MCPServers["codegraph"]
	return ok && json.Unmarshal(raw, &server) == nil && server.Command == "codegraph"
}

func detectedCodeGraphTargets(homeDir string) []string {
	reg, err := agents.NewDefaultRegistry()
	if err != nil {
		return nil
	}
	targets := make([]string, 0)
	for _, installed := range agents.DiscoverSelected(reg, homeDir) {
		compatibility, ok := codeGraphCompatibilityFor(installed.ID)
		if ok && compatibility.Strategy == codeGraphNative && compatibility.Target != "" {
			targets = append(targets, compatibility.Target)
		}
	}
	slices.Sort(targets)
	return slices.Compact(targets)
}

type codeGraphSnapshot struct {
	path   string
	data   []byte
	mode   os.FileMode
	exists bool
}

func snapshotCodeGraphPaths(paths []string) ([]codeGraphSnapshot, error) {
	snapshots := make([]codeGraphSnapshot, 0, len(paths))
	for _, path := range paths {
		info, err := os.Stat(path)
		if os.IsNotExist(err) {
			snapshots = append(snapshots, codeGraphSnapshot{path: path})
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("snapshot CodeGraph path %q: %w", path, err)
		}
		if info.IsDir() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("snapshot CodeGraph path %q: %w", path, err)
		}
		snapshots = append(snapshots, codeGraphSnapshot{path: path, data: data, mode: info.Mode(), exists: true})
	}
	return snapshots, nil
}

func restoreCodeGraphPaths(snapshots []codeGraphSnapshot) error {
	var restoreErr error
	for _, snapshot := range snapshots {
		if !snapshot.exists {
			if err := os.Remove(snapshot.path); err != nil && !os.IsNotExist(err) {
				restoreErr = fmt.Errorf("remove candidate-created CodeGraph file %q: %w", snapshot.path, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(snapshot.path), 0o755); err != nil {
			restoreErr = err
			continue
		}
		if err := os.WriteFile(snapshot.path, snapshot.data, snapshot.mode.Perm()); err != nil {
			restoreErr = err
			continue
		}
		if err := os.Chmod(snapshot.path, snapshot.mode); err != nil {
			restoreErr = err
		}
	}
	return restoreErr
}
