package tui

import (
	"reflect"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
)

func TestFirstInstallDefaultsToClaudeOnly(t *testing.T) {
	want := []model.AgentID{model.AgentClaudeCode}

	if got := NewModel(system.DetectionResult{}, "dev").Selection.Agents; !reflect.DeepEqual(got, want) {
		t.Fatalf("empty detection: Selection.Agents = %v, want %v", got, want)
	}

	detection := system.DetectionResult{
		Configs: []system.ConfigState{{Agent: string(model.AgentID("opencode")), Path: "/x", Exists: true, IsDirectory: true}},
	}
	if got := NewModel(detection, "dev").Selection.Agents; !reflect.DeepEqual(got, want) {
		t.Fatalf("opencode-only detection: Selection.Agents = %v, want %v", got, want)
	}
}
