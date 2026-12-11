package agentguidance

import "github.com/gentleman-programming/gentle-ai/v5/internal/model"

// Test-only seams. Production callers always pass the review contract source
// explicitly through RoutingOptions.ReviewContract / RenderOrchestratorWithSource;
// these helpers let tests render with the package-level fallback.

// SetReviewContractSource sets the package-level fallback used only when a
// caller supplies no source of its own. Production callers pass the source
// explicitly (RoutingOptions.ReviewContract); the fallback exists so tests can
// render with RoutingOptions{} after wiring it once in TestMain.
func SetReviewContractSource(source ReviewContractSource) {
	reviewContractMu.Lock()
	defer reviewContractMu.Unlock()
	reviewContractSource = source
}

// RenderOrchestrator composes the Claude Code orchestrator instructions: its
// asset with the shared ODD sections expanded, the native review execution
// contract bound to the runtime identity, and no template tokens. Any other
// runtime is rejected.
//
// It renders with the package-level review contract source; production callers
// use RenderOrchestratorWithSource or RoutingOptions.ReviewContract instead.
func RenderOrchestrator(agent model.AgentID) (string, error) {
	return RenderOrchestratorWithSource(agent, nil, "")
}
