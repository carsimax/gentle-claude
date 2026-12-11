package model

import (
	"strings"
	"testing"
)

func TestPresetsRetiredComponentsAbsent(t *testing.T) {
	presets := []PresetID{PresetFullGentleman, PresetEcosystemOnly, PresetMinimal, PresetCustom}
	personas := []PersonaID{PersonaGentleman, PersonaNeutral, PersonaCustom}
	for _, p := range presets {
		for _, persona := range personas {
			for _, c := range ComponentsForPreset(p, persona) {
				id := string(c)
				if strings.Contains(id, "gga") || strings.Contains(id, "opencode-gentle-logo") {
					t.Errorf("preset %q persona %q contains retired component %q", p, persona, id)
				}
			}
		}
	}
}
