package assets

import (
	"strings"
	"testing"
)

// A gate that rejects unresolved paths must distinguish promised future paths
// from paths claimed to have already been created or read. ODD orchestrators
// without a path-existence gate have no such rejection to qualify.
const plannedPathCarveOut = "A path the artifact explicitly marks as planned (to be created by a later apply) is not required to exist yet; only paths claimed as already created or read must resolve."

func rejectsPlannedPaths(content string) bool {
	return strings.Contains(content, "FAILS the gate.") && !strings.Contains(content, plannedPathCarveOut)
}

func TestPlannedPathGateDistinguishesUnqualifiedRejection(t *testing.T) {
	for _, tt := range []struct {
		name, content string
		rejects       bool
	}{
		{"unqualified gate", "A path that does not resolve FAILS the gate.", true},
		{"planned path exception", "A path that does not resolve FAILS the gate. " + plannedPathCarveOut, false},
		{"no path-existence gate", "Track planned implementation paths as tasks.", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := rejectsPlannedPaths(tt.content); got != tt.rejects {
				t.Errorf("rejectsPlannedPaths() = %v, want %v", got, tt.rejects)
			}
		})
	}
}
