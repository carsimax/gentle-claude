package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/carsimax/gentle-claude/v5/internal/catalog"
	"github.com/carsimax/gentle-claude/v5/internal/model"
	"github.com/carsimax/gentle-claude/v5/internal/system"
)

type InstallInput struct {
	Selection model.Selection
	Scope     InstallScope
	Channel   InstallChannel
	DryRun    bool

	// ClaudeOrchestratorModules opts a global install that selects Claude into
	// the user-global module pilot (#5256).
	ClaudeOrchestratorModules bool
}

func NormalizeInstallFlags(flags InstallFlags, detection system.DetectionResult) (InstallInput, error) {
	selection := model.Selection{}

	agents := defaultAgentsFromDetection(detection)
	if len(flags.Agents) > 0 {
		parsed, err := asAgentIDs(flags.Agents)
		if err != nil {
			return InstallInput{}, err
		}
		agents = parsed
	}
	selection.Agents = unique(agents)

	persona, personaRemapped, err := normalizePersona(flags.Persona)
	if err != nil {
		return InstallInput{}, err
	}
	if personaRemapped {
		fmt.Fprintln(personaNoticeWriter, personaAliasRemapNotice)
	}
	selection.Persona = persona

	preset, err := normalizePreset(flags.Preset)
	if err != nil {
		return InstallInput{}, err
	}
	selection.Preset = preset

	components, err := normalizeComponents(flags.Components, selection.Preset, selection.Persona)
	if err != nil {
		return InstallInput{}, err
	}

	selection.Components = components

	skills, err := normalizeSkills(flags.Skills)
	if err != nil {
		return InstallInput{}, err
	}
	selection.Skills = skills

	sddMode, err := normalizeSDDMode(flags.SDDMode)
	if err != nil {
		return InstallInput{}, err
	}
	selection.SDDMode = sddMode

	scope, err := ResolveInstallScope(flags.Scope)
	if err != nil {
		return InstallInput{}, err
	}
	// Rejected here, before the runtime is created or anything is written.
	if flags.ClaudeOrchestratorModules {
		hasClaude := containsAgent(selection.Agents, model.AgentClaudeCode)
		if scope != ScopeGlobal || !hasClaude {
			// --agent selects installation targets here, not the runtime calling
			// review. Preserve the caller's selection in the corrected command.
			agentNames := make([]string, 0, len(selection.Agents)+1)
			for _, agent := range selection.Agents {
				agentNames = append(agentNames, string(agent))
			}
			if !hasClaude {
				agentNames = append(agentNames, string(model.AgentClaudeCode))
			}
			agents := strings.Join(agentNames, ",")
			if scope != ScopeGlobal {
				return InstallInput{}, fmt.Errorf("--claude-orchestrator-modules requires --scope global, got %q; rerun gentle-claude install --agent %s --scope global --claude-orchestrator-modules", scope, agents)
			}
			return InstallInput{}, fmt.Errorf("--claude-orchestrator-modules requires the claude-code agent in the selection; rerun gentle-claude install --agent %s --scope global --claude-orchestrator-modules", agents)
		}
	}

	if flags.ClaudePermissionMode != "" {
		mode, err := model.ParseClaudePermissionMode(flags.ClaudePermissionMode)
		if err != nil {
			return InstallInput{}, err
		}
		selection.ClaudePermissionMode = mode
		// An explicit permission mode applies the permissions component even
		// when the preset or component list lacks it.
		// Other agents keep their prior include-permissions behavior.
		if !selection.HasComponent(model.ComponentPermission) {
			selection.Components = append(selection.Components, model.ComponentPermission)
			selection.PermissionClaudeOnly = true
		}
	}

	channel, err := ResolveInstallChannel(flags.Channel)
	if err != nil {
		return InstallInput{}, err
	}

	return InstallInput{Selection: selection, Scope: scope, Channel: channel, DryRun: flags.DryRun, ClaudeOrchestratorModules: flags.ClaudeOrchestratorModules}, nil
}

// validateInstallModifierConsumers checks explicit payloads against the final plan,
// after dependency expansion. Implicit defaults and custom persona opt-out do not
// request a component payload.
func validateInstallModifierConsumers(flags InstallFlags, selection model.Selection, components []model.ComponentID) error {
	modifiers := []struct {
		flag     string
		explicit bool
		consumer model.ComponentID
	}{
		{"--persona", strings.TrimSpace(flags.Persona) != "" && selection.Persona != model.PersonaCustom, model.ComponentPersona},
		{"--skill/--skills", len(flags.Skills) > 0, model.ComponentSkills},
	}
	for _, modifier := range modifiers {
		if !modifier.explicit {
			continue
		}
		found := false
		for _, component := range components {
			if component == modifier.consumer {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("%s requires component %s in the resolved install plan; rerun gentle-claude install with --component %s added to your existing component list, or remove %s", modifier.flag, modifier.consumer, modifier.consumer, modifier.flag)
		}
	}
	return nil
}

// personaAliasRemapNotice is printed whenever the legacy
// gentleman-neutral-artifacts alias is remapped to the neutral persona.
const personaAliasRemapNotice = `"gentleman-neutral-artifacts" now maps to "neutral". For a voseo conversation use --persona gentleman.`

// personaNoticeWriter is swappable in tests.
var personaNoticeWriter io.Writer = os.Stderr

// normalizePersona resolves a --persona flag or persisted state value.
// The second return is true when the legacy gentleman-neutral-artifacts
// alias was remapped to neutral: its name promised a neutral tone, so the
// name now wins; users who want voseo have --persona gentleman.
func normalizePersona(value string) (model.PersonaID, bool, error) {
	if strings.TrimSpace(value) == "" {
		return model.PersonaGentleman, false, nil
	}

	switch model.PersonaID(value) {
	case model.PersonaGentlemanNeutralArtifacts:
		return model.PersonaNeutral, true, nil
	case model.PersonaGentleman, model.PersonaNeutral, model.PersonaCustom:
		return model.PersonaID(value), false, nil
	default:
		return "", false, fmt.Errorf("unsupported persona %q", value)
	}
}

func normalizePreset(value string) (model.PresetID, error) {
	if strings.TrimSpace(value) == "" {
		return model.PresetFullGentleman, nil
	}

	switch model.PresetID(value) {
	case model.PresetFullGentleman, model.PresetEcosystemOnly, model.PresetMinimal, model.PresetCustom:
		return model.PresetID(value), nil
	default:
		return "", fmt.Errorf("unsupported preset %q", value)
	}
}

func normalizeComponents(values []string, preset model.PresetID, persona model.PersonaID) ([]model.ComponentID, error) {
	if len(values) == 0 {
		return componentsForPreset(preset, persona), nil
	}

	allowed := map[model.ComponentID]struct{}{}
	for _, component := range catalog.MVPComponents() {
		allowed[component.ID] = struct{}{}
	}

	components := []model.ComponentID{}
	for _, raw := range values {
		component := model.ComponentID(raw)
		if _, ok := allowed[component]; !ok {
			return nil, fmt.Errorf("unsupported component %q", raw)
		}
		components = append(components, component)
	}

	return unique(components), nil
}

func normalizeSkills(values []string) ([]model.SkillID, error) {
	if len(values) == 0 {
		return nil, nil
	}

	allowed := map[model.SkillID]struct{}{}
	for _, skill := range catalog.MVPSkills() {
		allowed[skill.ID] = struct{}{}
	}

	skills := []model.SkillID{}
	for _, raw := range values {
		skill := model.SkillID(raw)
		if _, ok := allowed[skill]; !ok {
			return nil, fmt.Errorf("unsupported skill %q", raw)
		}
		skills = append(skills, skill)
	}

	return unique(skills), nil
}

func normalizeSDDMode(value string) (model.SDDModeID, error) {
	if strings.TrimSpace(value) == "" {
		return "", nil
	}

	switch model.SDDModeID(value) {
	case model.SDDModeSingle, model.SDDModeMulti:
		return model.SDDModeID(value), nil
	default:
		return "", fmt.Errorf("unsupported sdd-mode %q (valid: single, multi)", value)
	}
}

func componentsForPreset(preset model.PresetID, persona model.PersonaID) []model.ComponentID {
	return model.ComponentsForPreset(preset, persona)
}

// defaultAgentsFromDetection returns the agents an install or sync targets
// when none is named. Claude Code is the only supported agent.
func defaultAgentsFromDetection(detection system.DetectionResult) []model.AgentID {
	return []model.AgentID{model.AgentClaudeCode}
}

// asAgentIDs converts raw --agent/--agents flag values into model.AgentID,
// rejecting any value that is not a real, supported agent. The valid set is
// derived from catalog.AllAgents() -- the same canonical agent registry used
// by internal/app/app.go's default agent list -- so it can never drift from
// a hand-written list (install/sync surface audit finding 3: an unknown
// value like `cluade` previously converted silently and was later dropped
// without any error, so `gentle-claude sync --agent cluade` reported success
// having synced nothing).
// errUnsupportedRuntime rejects every runtime other than Claude Code. The text
// matches the error the guidance renderer returns for the same condition.
var errUnsupportedRuntime = errors.New("unsupported runtime: only claude-code is supported") // refusal:by-design operator-knowledge: only the caller can choose a supported runtime, and claude-code is the only one

// rejectRetiredRuntimes fails when a mutating install or sync selects any
// runtime other than Claude Code, before a file is written. Dry runs only
// preview and stay permissive.
func rejectRetiredRuntimes(agents []model.AgentID) error {
	for _, id := range agents {
		if id != model.AgentClaudeCode {
			return fmt.Errorf("%w: %q", errUnsupportedRuntime, string(id))
		}
	}
	return nil
}

func asAgentIDs(values []string) ([]model.AgentID, error) {
	supported := catalog.AllAgents()
	allowed := make(map[model.AgentID]struct{}, len(supported))
	for _, agent := range supported {
		allowed[agent.ID] = struct{}{}
	}

	agents := make([]model.AgentID, 0, len(values))
	for _, value := range values {
		id := model.AgentID(value)
		if _, ok := allowed[id]; !ok {
			return nil, fmt.Errorf("%w: %q", errUnsupportedRuntime, value)
		}
		agents = append(agents, id)
	}

	return agents, nil
}

func unique[T comparable](items []T) []T {
	seen := make(map[T]struct{}, len(items))
	result := make([]T, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}

	return result
}

// orchestratorModeNotice is printed once when the retired --orchestrator-mode
// flag is passed.
const orchestratorModeNotice = "--orchestrator-mode is deprecated and ignored: organic is the only orchestrator workflow"

// orchestratorModeNoticeWriter is swappable in tests.
var orchestratorModeNoticeWriter io.Writer = os.Stderr

// acceptDeprecatedOrchestratorMode keeps the retired --orchestrator-mode flag
// parsing for existing scripts: both former values are accepted, ignored, and
// warned about on stderr; any other value is still rejected.
func acceptDeprecatedOrchestratorMode(raw string) error {
	if raw != "organic" && raw != "full-delegation" {
		return fmt.Errorf("invalid Claude orchestrator mode %q (valid values: organic, full-delegation); the flag is deprecated and ignored, so omit it or run `gentle-claude help` for the supported flags", raw)
	}
	fmt.Fprintln(orchestratorModeNoticeWriter, orchestratorModeNotice)
	return nil
}
