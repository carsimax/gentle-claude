package communitytool

import "errors"

// Pi support was removed in the claude-only fork. This file keeps only the
// exported identifiers still referenced by internal/cli and
// internal/components/uninstall; every function is a no-op.
//
// TODO(claude-only C3 wave 3): remove this file after consumers.

// ErrPiCodeGraphAdapterHealthUnavailable is retained for consumers only.
var ErrPiCodeGraphAdapterHealthUnavailable = errors.New("Pi MCP adapter health is not machine-verifiable")

// PiCodeGraphEffectiveMCPProbe is retained for consumers only.
type PiCodeGraphEffectiveMCPProbe func(mcpPath string) (PiCodeGraphMCPProbeResult, error)

// PiCodeGraphOptions is retained for consumers only.
type PiCodeGraphOptions struct {
	HomeDir           string
	WorkspaceDir      string
	Selected          bool
	EffectiveMCPProbe PiCodeGraphEffectiveMCPProbe
}

// PiCodeGraphResult is retained for consumers only.
type PiCodeGraphResult struct {
	Changed       bool
	Files         []string
	ManualActions []string
}

// PiCodeGraphMCPTool is retained for consumers only.
type PiCodeGraphMCPTool struct {
	Name        string         `json:"name"`
	InputSchema map[string]any `json:"inputSchema"`
}

// PiCodeGraphMCPProbeResult is retained for consumers only.
type PiCodeGraphMCPProbeResult struct {
	AdapterAvailable bool
	Initialized      bool
	Tools            []PiCodeGraphMCPTool
}

// PreservePiCodeGraphPending returns its inputs unchanged.
func PreservePiCodeGraphPending(result PiCodeGraphResult, err error) (PiCodeGraphResult, error) {
	return result, err
}

// ReconcilePiCodeGraph is a no-op.
func ReconcilePiCodeGraph(options PiCodeGraphOptions) (PiCodeGraphResult, error) {
	return PiCodeGraphResult{}, nil
}

// PiCodeGraphPaths reports no managed paths.
func PiCodeGraphPaths(homeDir, workspaceDir string) []string { return nil }

// PiCodeGraphManifestPath reports no manifest.
func PiCodeGraphManifestPath(homeDir string) string { return "" }

// RefreshPiCodeGraphIfConfigured is a no-op.
func RefreshPiCodeGraphIfConfigured(homeDir, workspaceDir string) (PiCodeGraphResult, bool, error) {
	return PiCodeGraphResult{}, false, nil
}

// UninstallPiCodeGraph is a no-op.
func UninstallPiCodeGraph(homeDir string) (PiCodeGraphResult, error) {
	return PiCodeGraphResult{}, nil
}
