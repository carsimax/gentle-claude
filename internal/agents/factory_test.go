package agents

import (
	"errors"
	"reflect"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
)

func TestFactoryResolvesClaudeAdapter(t *testing.T) {
	adapter, err := NewAdapter(model.AgentClaudeCode)
	if err != nil {
		t.Fatalf("NewAdapter(%q) returned error: %v", model.AgentClaudeCode, err)
	}

	if got := adapter.Agent(); got != model.AgentClaudeCode {
		t.Fatalf("adapter.Agent() = %q, want %q", got, model.AgentClaudeCode)
	}
}

func TestDefaultRegistrySupportedAgentsMatchesFactoryAgents(t *testing.T) {
	registry, err := NewDefaultRegistry()
	if err != nil {
		t.Fatalf("NewDefaultRegistry() returned error: %v", err)
	}

	want := []model.AgentID{model.AgentClaudeCode}

	if got := registry.SupportedAgents(); !reflect.DeepEqual(got, want) {
		t.Fatalf("SupportedAgents() = %v, want %v", got, want)
	}
}

func TestFactoryRejectsRetiredAgents(t *testing.T) {
	for _, id := range []model.AgentID{model.AgentID("opencode"), model.AgentID("codex"), model.AgentID("pi"), model.AgentID("openclaw-beta")} {
		_, err := NewAdapter(id)
		if err == nil {
			t.Fatalf("NewAdapter(%q) expected unsupported agent error", id)
		}
		if !errors.Is(err, ErrAgentNotSupported) {
			t.Fatalf("NewAdapter(%q) error = %v, want ErrAgentNotSupported", id, err)
		}
	}
}

// TestScanConfigsAgreesWithAdapterGlobalConfigDir pins scan-vs-adapter agreement:
// every registered adapter's GlobalConfigDir must match the path reported by ScanConfigs.
func TestScanConfigsAgreesWithAdapterGlobalConfigDir(t *testing.T) {
	t.Setenv("COPILOT_HOME", "")
	home := t.TempDir()
	cfg := make(map[string]string)
	for _, c := range system.ScanConfigs(home) {
		cfg[c.Agent] = c.Path
	}
	reg, _ := NewDefaultRegistry()
	for _, id := range reg.SupportedAgents() {
		if a, ok := reg.Get(id); ok && cfg[string(id)] != a.GlobalConfigDir(home) {
			t.Errorf("agent %q: ScanConfigs=%q, want %q", id, cfg[string(id)], a.GlobalConfigDir(home))
		}
	}
}
