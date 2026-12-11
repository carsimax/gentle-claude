package providercontractbundle

import (
	"fmt"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

// reviewExecutionContractFor reports that no runtime has a bundled review
// execution contract: Claude, the only runtime, receives it through its
// installed system prompt, so the orchestration channel is empty.
func reviewExecutionContractFor(agent model.AgentID) (string, error) {
	return "", fmt.Errorf("%s has no bundled review execution contract", agent)
}
