package persona

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/internal/agents"
	piagent "github.com/gentleman-programming/gentle-ai/v5/internal/agents/pi"
	"github.com/gentleman-programming/gentle-ai/v5/internal/assets"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

type InjectionResult struct {
	Changed bool
	Files   []string
}

// PiPersonaConfigPath returns the managed Pi persona state path beneath rootDir.
//
// TODO(claude-only C3 wave 3): remove the Pi helpers after consumers
// (PiPersonaConfigPath, PiGlobalPersonaConfigPath, InjectPiPersonaAt).
//
// Pi resolves this file relative to the active agent configuration root, which
// is the user's home for global install and the workspace for workspace install.
func PiPersonaConfigPath(rootDir string) string {
	return filepath.Join(rootDir, ".pi", "gentle-ai", "persona.json")
}

// PiGlobalPersonaConfigPath returns the persona state path of a global
// install: persona.json in gentle-pi's config folder, which
// GENTLE_AI_PI_CONFIG_DIR relocates (default <homeDir>/.pi/gentle-ai).
func PiGlobalPersonaConfigPath(homeDir string) string {
	return filepath.Join(piagent.GentlePiConfigDir(homeDir), "persona.json")
}

// InjectPiPersonaAt writes the small runtime config consumed by gentle-pi to
// an exact persona.json path (PiPersonaConfigPath for a workspace,
// PiGlobalPersonaConfigPath for a global install). Custom personas remain
// user-owned and therefore intentionally do nothing.
func InjectPiPersonaAt(path string, persona model.PersonaID) (InjectionResult, error) {
	if strings.TrimSpace(path) == "" {
		return InjectionResult{}, fmt.Errorf("Pi persona path must not be empty")
	}
	if persona == model.PersonaCustom {
		return InjectionResult{}, nil
	}

	mode := string(persona)
	if mode == "" {
		mode = string(model.PersonaGentleman)
	}
	content, err := json.MarshalIndent(struct {
		Mode string `json:"mode"`
	}{Mode: mode}, "", "  ")
	if err != nil {
		return InjectionResult{}, fmt.Errorf("encode Pi persona config: %w", err)
	}
	content = append(content, '\n')

	writeResult, err := filemerge.WriteFileAtomic(path, content, 0o644)
	if err != nil {
		return InjectionResult{}, err
	}
	return InjectionResult{Changed: writeResult.Changed, Files: []string{path}}, nil
}

// outputStyleOverlayJSON is the settings.json overlay to enable the selected
// managed Claude Code output style.
func outputStyleOverlayJSON(name string) []byte {
	return []byte(fmt.Sprintf("{\n  \"outputStyle\": %q\n}\n", name))
}

// Inject performs a full persona injection: the marker-bound markdown block
// and the Claude Code output-style overlay. Used by `gentle-ai install`.
func Inject(homeDir string, adapter agents.Adapter, persona model.PersonaID) (InjectionResult, error) {
	return injectInternal(homeDir, adapter, persona)
}

// InjectAtSettingsPath is retained for existing callers; the settings path
// override only ever applied to OpenCode and is ignored.
//
// TODO(claude-only C3 wave 3): remove after consumers.
func InjectAtSettingsPath(homeDir string, adapter agents.Adapter, persona model.PersonaID, settingsPath string) (InjectionResult, error) {
	return injectInternal(homeDir, adapter, persona)
}

// InjectForSync regenerates the persona assets that `gentle-ai sync` is
// allowed to touch: the marker-bound persona block in the agent's prompt file
// and the Gentleman output-style file + outputStyle settings overlay.
func InjectForSync(homeDir string, adapter agents.Adapter, persona model.PersonaID) (InjectionResult, error) {
	return injectInternal(homeDir, adapter, persona)
}

// InjectForSyncAtSettingsPath is retained for existing callers; the settings
// path override only ever applied to OpenCode and is ignored.
//
// TODO(claude-only C3 wave 3): remove after consumers.
func InjectForSyncAtSettingsPath(homeDir string, adapter agents.Adapter, persona model.PersonaID, settingsPath string) (InjectionResult, error) {
	return injectInternal(homeDir, adapter, persona)
}

func injectInternal(homeDir string, adapter agents.Adapter, persona model.PersonaID) (InjectionResult, error) {
	persona = canonicalPersona(persona)
	if !adapter.SupportsSystemPrompt() {
		return InjectionResult{}, nil
	}

	// Custom persona does nothing — user keeps their own config.
	if persona == model.PersonaCustom {
		return InjectionResult{}, nil
	}

	files := make([]string, 0, 3)
	changed := false

	content := personaContent(adapter.Agent(), persona, residualChannel(adapter))
	if content == "" {
		return InjectionResult{}, nil
	}

	// 1. Inject the marker-bound persona section into the system prompt file.
	promptPath := adapter.SystemPromptFile(homeDir)
	existing, err := readFileOrEmpty(promptPath)
	if err != nil {
		return InjectionResult{}, err
	}

	// Auto-heal: strip any legacy free-text Gentleman persona block that was
	// written before the marker-based injection system existed.
	// StripLegacyPersonaBlock requires ALL three fingerprints to be present in
	// the pre-marker zone before stripping.
	healed := filemerge.StripLegacyPersonaBlock(existing)

	// Also strip legacy Agent Teams Lite block (standalone ATL installer leftover).
	healed = filemerge.StripLegacyATLBlock(healed)

	updated := filemerge.InjectMarkdownSection(healed, "persona", content)

	writeResult, err := filemerge.WriteFileAtomic(promptPath, []byte(updated), 0o644)
	if err != nil {
		return InjectionResult{}, err
	}
	changed = changed || writeResult.Changed
	files = append(files, promptPath)

	// 2. Write the selected managed output style, then remove only the retired
	// resources declared by the persona plan. The backup/verify callers derive
	// their paths from this same plan.
	plan := ResourcePlanFor(persona)
	style, selectedStyle := plan.OutputStyle()
	if adapter.SupportsOutputStyles() {
		stylePaths := plan.OutputStylePaths(adapter.OutputStyleDir(homeDir))
		if selectedStyle && stylePaths.Write != "" {
			styleResult, err := filemerge.WriteFileAtomic(stylePaths.Write, []byte(assets.MustRead(style.AssetPath)), 0o644)
			if err != nil {
				return InjectionResult{}, err
			}
			changed = changed || styleResult.Changed
			files = append(files, stylePaths.Write)
		}

		settingsPath := adapter.SettingsPath(homeDir)
		if selectedStyle && settingsPath != "" {
			var settingsResult filemerge.WriteResult
			var err error
			if persona == model.PersonaNeutral {
				settingsResult, err = mergeJSONFileToleratingMalformed(settingsPath, outputStyleOverlayJSON(style.Name))
			} else {
				settingsResult, err = mergeJSONFile(settingsPath, outputStyleOverlayJSON(style.Name))
			}
			if err != nil {
				return InjectionResult{}, err
			}
			changed = changed || settingsResult.Changed
			files = append(files, settingsPath)
		} else if settingsPath != "" {
			removed, err := removeJSONKeyIfValue(settingsPath, "outputStyle", "Gentleman")
			if err != nil {
				return InjectionResult{}, fmt.Errorf("clean outputStyle from settings: %w", err)
			}
			if removed {
				changed = true
				files = append(files, settingsPath)
			}
		}

		for _, retiredPath := range stylePaths.Remove {
			styleRemoved, err := removeFileAtomic(retiredPath)
			if err != nil {
				return InjectionResult{}, fmt.Errorf("remove retired output style: %w", err)
			}
			if styleRemoved {
				changed = true
				files = append(files, retiredPath)
			}
		}
	}

	return InjectionResult{Changed: changed, Files: files}, nil
}

// isExactLegacyPersonaAsset returns true when the file content is an exact
// match of one of the known persona assets (gentleman or neutral). This handles
// the case where an old installer wrote the asset as the entire file with no
// markers — we can safely replace it because there is zero user content.
func isExactLegacyPersonaAsset(existing string) bool {
	trimmed := strings.TrimSpace(existing)
	if trimmed == "" {
		return false
	}
	for _, assetPath := range []string{
		"opencode/persona-gentleman.md",
		"generic/persona-gentleman.md",
		"generic/persona-neutral.md",
	} {
		asset := strings.TrimSpace(assets.MustRead(assetPath))
		if trimmed == asset {
			return true
		}
	}
	return false
}

// stripExactLegacyPersonaAsset removes installer-owned legacy persona content
// from existing when it is byte-for-byte one of the known legacy persona
// assets. Two safe cases are handled:
//
//  1. The whole file is the legacy asset (no markers at all) — the old
//     installer owned the entire file, so it can be replaced wholesale.
//  2. The pre-marker zone (content before the first <!-- gentle-ai: -->
//     marker) is exactly the legacy asset, followed by managed sections that
//     later install steps appended (engram, SDD). Only the installer-owned
//     zone is removed; every marker section is preserved. This migrates the
//     markerless persona prose written by installers up to v1.43.2
//     (issue #981).
//
// Anything else — including user content that merely resembles the persona —
// is returned unchanged.
func stripExactLegacyPersonaAsset(existing string) string {
	if strings.TrimSpace(existing) == "" {
		return existing
	}
	firstMarkerIdx := strings.Index(existing, "<!-- gentle-ai:")
	if firstMarkerIdx < 0 {
		if isExactLegacyPersonaAsset(existing) {
			return ""
		}
		return existing
	}
	if isExactLegacyPersonaAsset(existing[:firstMarkerIdx]) {
		return existing[firstMarkerIdx:]
	}
	return existing
}

// isGentlemanConversationPersona reports whether the persona keeps the voseo
// conversation tone. The gentleman-neutral-artifacts legacy alias is remapped
// to neutral (cli.normalizePersona in internal/cli/validate.go) and is
// intentionally NOT gentleman here.
func isGentlemanConversationPersona(persona model.PersonaID) bool {
	return persona == model.PersonaGentleman
}

// residualChannel reports whether the adapter already delivers tone/language/
// philosophy content through an active output-style channel that loads every
// session, making the system-prompt persona section redundant for that
// content.
func residualChannel(adapter agents.Adapter) bool {
	return adapter.SupportsOutputStyles()
}

// personaContent returns the persona asset for the given agent and persona.
func personaContent(agent model.AgentID, persona model.PersonaID, residualContentAvailable bool) string {
	persona = canonicalPersona(persona)
	switch persona {
	case model.PersonaNeutral:
		return neutralPersonaContent(agent, residualContentAvailable)
	case model.PersonaCustom:
		return ""
	default:
		return gentlemanPersonaContent(agent)
	}
}

func neutralPersonaContent(agent model.AgentID, residualContentAvailable bool) string {
	if residualContentAvailable && agent == model.AgentClaudeCode {
		return assets.MustRead("claude/persona-neutral-residual.md")
	}
	return assets.MustRead("generic/persona-neutral.md")
}

func gentlemanPersonaContent(agent model.AgentID) string {
	// The Claude Gentleman asset is already residual/slim in place; unlike
	// Neutral, there is no separate residual variant to choose here.
	if agent == model.AgentClaudeCode {
		return assets.MustRead("claude/persona-gentleman.md")
	}
	return assets.MustRead("generic/persona-gentleman.md")
}

// mergeJSONFile merges overlay into the settings at path. The shared merge
// normalizes the document to strict JSON.
func mergeJSONFile(path string, overlay []byte) (filemerge.WriteResult, error) {
	baseJSON, err := osReadFile(path)
	if err != nil {
		return filemerge.WriteResult{}, err
	}
	merged, err := filemerge.MergeJSONObjectsForPath(path, baseJSON, overlay)
	if err != nil {
		return filemerge.WriteResult{}, err
	}
	return filemerge.WriteFileAtomic(path, merged, filemerge.ExistingFileMode(path, 0o644))
}

func mergeJSONFileToleratingMalformed(path string, overlay []byte) (filemerge.WriteResult, error) {
	result, err := mergeJSONFile(path, overlay)
	if err == nil {
		return result, nil
	}
	if strings.Contains(err.Error(), "invalid character") || strings.Contains(err.Error(), "unexpected end of JSON") {
		return filemerge.WriteResult{}, nil
	}
	return filemerge.WriteResult{}, err
}

var osReadFile = func(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read json file %q: %w", path, err)
	}

	return content, nil
}

func readFileOrEmpty(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("read file %q: %w", path, err)
	}
	return string(data), nil
}

var osRemove = os.Remove

// SetRemoveForTest replaces the file removal used by persona injection for the
// duration of a test and restores the original after the test completes.
// Exported so that external test packages (e.g. internal/cli) can fail a real
// removal inside the install and sync pipelines.
func SetRemoveForTest(t interface {
	Helper()
	Cleanup(func())
}, remove func(string) error) {
	t.Helper()
	orig := osRemove
	osRemove = remove
	t.Cleanup(func() { osRemove = orig })
}

// removeFileAtomic removes path if it exists. Returns true when the file was
// present and successfully deleted, false when it did not exist. Any other
// OS-level error is returned as-is.
func removeFileAtomic(path string) (bool, error) {
	err := osRemove(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// removeJSONKeyIfValue reads the JSON object at path, removes the top-level key
// only when its current string value equals wantValue, and writes the result
// back atomically. Returns true when the key was actually removed.
// If the file does not exist, the key is absent, or the value differs, it is
// a no-op and returns false.
func removeJSONKeyIfValue(path, key, wantValue string) (bool, error) {
	raw, err := osReadFile(path)
	if err != nil {
		return false, err
	}
	if len(raw) == 0 {
		return false, nil
	}

	root := map[string]any{}
	if err := json.Unmarshal(raw, &root); err != nil {
		// Malformed settings — leave untouched to avoid data loss.
		return false, nil
	}

	current, ok := root[key]
	if !ok {
		return false, nil
	}
	if current != wantValue {
		// User has a different value — do not touch it.
		return false, nil
	}

	delete(root, key)

	encoded, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return false, fmt.Errorf("marshal settings after cleanup: %w", err)
	}
	encoded = append(encoded, '\n')

	if _, err := filemerge.WriteFileAtomic(path, encoded, filemerge.ExistingFileMode(path, 0o644)); err != nil {
		return false, err
	}
	return true, nil
}
