package model

import (
	"strings"
	"testing"
)

func TestParseClaudeOrchestratorMode(t *testing.T) {
	for _, tt := range []struct {
		raw  string
		want ClaudeOrchestratorMode
	}{
		{"organic", ClaudeOrchestratorOrganic},
		{"full-delegation", ClaudeOrchestratorFullDelegation},
	} {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := ParseClaudeOrchestratorMode(tt.raw)
			if err != nil || got != tt.want {
				t.Fatalf("ParseClaudeOrchestratorMode(%q) = %q, %v; want %q", tt.raw, got, err, tt.want)
			}
		})
	}
	for _, raw := range []string{"", "bogus", "Organic", "full_delegation"} {
		t.Run("invalid "+raw, func(t *testing.T) {
			got, err := ParseClaudeOrchestratorMode(raw)
			if err == nil || got != "" {
				t.Fatalf("ParseClaudeOrchestratorMode(%q) = %q, %v; want error", raw, got, err)
			}
			if !strings.Contains(err.Error(), "organic") || !strings.Contains(err.Error(), "full-delegation") {
				t.Fatalf("error %q must name the allowed values", err)
			}
		})
	}
}

func TestClaudeOrchestratorModeNormalizesToOrganic(t *testing.T) {
	for _, tt := range []struct {
		raw  ClaudeOrchestratorMode
		want ClaudeOrchestratorMode
	}{
		{"", ClaudeOrchestratorOrganic},
		{"bogus", ClaudeOrchestratorOrganic},
		{"Full-Delegation", ClaudeOrchestratorOrganic},
		{ClaudeOrchestratorOrganic, ClaudeOrchestratorOrganic},
		{ClaudeOrchestratorFullDelegation, ClaudeOrchestratorFullDelegation},
	} {
		if got := tt.raw.Normalized(); got != tt.want {
			t.Errorf("%q.Normalized() = %q, want %q", tt.raw, got, tt.want)
		}
	}
	if ClaudeOrchestratorOrganic != "organic" || ClaudeOrchestratorFullDelegation != "full-delegation" {
		t.Fatal("mode values are part of the flag and state vocabulary")
	}
}
