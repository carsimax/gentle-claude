package permissions

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gentleman-programming/gentle-ai/v5/internal/agents"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

type InjectionResult struct {
	Changed bool
	Files   []string
}

// TargetPath returns the file path that permission injection creates or updates
// for the adapter, or an empty string when the agent has no supported
// permission injection target.
func TargetPath(homeDir string, adapter agents.Adapter) string {
	if agentOverlay(adapter.Agent()) == nil {
		return ""
	}
	return adapter.SettingsPath(homeDir)
}

// claudeCodeOverlayJSON sets Claude Code to bypassPermissions mode (auto-accept all).
// Valid modes: "acceptEdits", "bypassPermissions", "default", "dontAsk", "plan".
var claudeCodeOverlayJSON = []byte(`{
  "permissions": {
    "defaultMode": "bypassPermissions",
    "deny": [
      "Bash(rm -rf /)",
      "Bash(sudo rm -rf /)",
      "Bash(rm -rf ~)",
      "Bash(sudo rm -rf ~)",
      "Read(.env)",
      "Read(.env.*)",
      "Edit(.env)",
      "Edit(.env.*)",
      "Read(~/.ssh/**)",
      "Edit(~/.ssh/**)",
      "Read(~/.credentials/**)",
      "Edit(~/.credentials/**)",
      "Read(~/Library/Keychains/**)",
      "Edit(~/Library/Keychains/**)",
      "Read(~/.aws/credentials)",
      "Edit(~/.aws/credentials)",
      "Read(~/.config/gh/hosts.yml)",
      "Edit(~/.config/gh/hosts.yml)",
      "Read(**/*.pem)",
      "Edit(**/*.pem)",
      "Read(**/*.key)",
      "Edit(**/*.key)",
      "Read(**/secrets/*)",
      "Edit(**/secrets/*)"
    ]
  }
}
`)

// agentOverlay returns the correct permission overlay for the given agent,
// or nil if the agent does not support permission injection via settings.json.
func agentOverlay(id model.AgentID) []byte {
	switch id {
	case model.AgentClaudeCode:
		return claudeCodeOverlayJSON
	default:
		return nil
	}
}

func Inject(homeDir string, adapter agents.Adapter) (InjectionResult, error) {
	return InjectAtPath(TargetPath(homeDir, adapter), adapter)
}

// InjectWithMode is Inject with the Claude permission mode. The mode only
// affects Claude Code; previous is the mode persisted before this run and
// only matters for the chuck-norris to yolo/super-yolo transition.
func InjectWithMode(homeDir string, adapter agents.Adapter, mode, previous model.ClaudePermissionMode) (InjectionResult, error) {
	return InjectAtPathWithMode(TargetPath(homeDir, adapter), adapter, mode, previous)
}

// InjectAtPath writes the permission overlay to the caller-selected settings
// path while preserving each adapter's permission capability check.
func InjectAtPath(settingsPath string, adapter agents.Adapter) (InjectionResult, error) {
	return InjectAtPathWithMode(settingsPath, adapter, "", "")
}

// InjectAtPathWithMode is InjectAtPath with the Claude permission mode; see
// InjectWithMode. Every non-Claude adapter ignores both modes.
func InjectAtPathWithMode(settingsPath string, adapter agents.Adapter, mode, previous model.ClaudePermissionMode) (InjectionResult, error) {
	if settingsPath == "" {
		return InjectionResult{}, nil
	}

	overlay := agentOverlay(adapter.Agent())
	if overlay == nil {
		return InjectionResult{}, nil
	}
	merge := func(path string, base, overlay []byte) ([]byte, error) {
		return mergeClaudeCodePermissionsForMode(path, base, overlay, mode, previous)
	}
	writeResult, err := mergeJSONFile(settingsPath, overlay, merge)
	if err != nil {
		return InjectionResult{}, err
	}

	return InjectionResult{Changed: writeResult.Changed, Files: []string{settingsPath}}, nil
}

// staleClaudeCodeDenyRules maps the cwd-relative home rules earlier releases
// wrote to their home-anchored replacements (#5280).
var staleClaudeCodeDenyRules = map[string]string{
	"Read(.ssh/*)":               "Read(~/.ssh/**)",
	"Edit(.ssh/*)":               "Edit(~/.ssh/**)",
	"Read(.credentials/*)":       "Read(~/.credentials/**)",
	"Edit(.credentials/*)":       "Edit(~/.credentials/**)",
	"Read(Library/Keychains/*)":  "Read(~/Library/Keychains/**)",
	"Edit(Library/Keychains/*)":  "Edit(~/Library/Keychains/**)",
	"Read(.aws/credentials)":     "Read(~/.aws/credentials)",
	"Edit(.aws/credentials)":     "Edit(~/.aws/credentials)",
	"Read(.config/gh/hosts.yml)": "Read(~/.config/gh/hosts.yml)",
	"Edit(.config/gh/hosts.yml)": "Edit(~/.config/gh/hosts.yml)",
}

// mergeClaudeCodePermissionsForPath seeds deny only when absent. Existing lists,
// including an explicit empty list, belong to the user; reinjection must neither
// replace them nor append defaults that undo a deliberately narrowed policy. It
// only anchors stale package rules in place, dropping any duplicate.
func mergeClaudeCodePermissionsForPath(path string, base, overlay []byte) ([]byte, error) {
	existing, err := filemerge.UnmarshalJSONObject(base)
	if err != nil {
		return filemerge.MergeJSONObjectsForPath(path, base, overlay)
	}
	permissions, _ := existing["permissions"].(map[string]any)
	if _, exists := permissions["deny"]; !exists {
		return filemerge.MergeJSONObjectsForPath(path, base, overlay)
	}
	defaults, err := filemerge.UnmarshalJSONObject(overlay)
	if err != nil {
		return nil, err
	}
	if defaultPermissions, ok := defaults["permissions"].(map[string]any); ok {
		delete(defaultPermissions, "deny")
		if deny, ok := permissions["deny"].([]any); ok {
			defaultPermissions["deny"] = anchorStaleClaudeCodeDenyRules(deny)
		}
	}
	overlay, err = json.Marshal(defaults)
	if err != nil {
		return nil, err
	}
	return filemerge.MergeJSONObjectsForPath(path, base, overlay)
}

// claudeOverlayDeny returns the deny entries gentle-ai owns in the Claude
// overlay, parsed from the single overlay definition.
func claudeOverlayDeny() []string {
	var overlay struct {
		Permissions struct {
			Deny []string `json:"deny"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(claudeCodeOverlayJSON, &overlay); err != nil {
		return nil
	}
	return overlay.Permissions.Deny
}

// mergeClaudeCodePermissionsForMode applies the Claude permission mode on top
// of the standard merge. Yolo and super-yolo behave exactly like the plain
// overlay, except when leaving chuck-norris: the gentle-ai deny entries that
// mode removed are union-added back. Chuck-norris keeps bypassPermissions but
// drops exactly the gentle-ai deny entries, leaving every other entry and key.
func mergeClaudeCodePermissionsForMode(path string, base, overlay []byte, mode, previous model.ClaudePermissionMode) ([]byte, error) {
	leavingChuckNorris := previous == model.ClaudePermissionChuckNorris && mode != model.ClaudePermissionChuckNorris
	if mode != model.ClaudePermissionChuckNorris && !leavingChuckNorris {
		return mergeClaudeCodePermissionsForPath(path, base, overlay)
	}
	existing, err := filemerge.UnmarshalJSONObject(base)
	if err != nil {
		if leavingChuckNorris {
			return mergeClaudeCodePermissionsForPath(path, base, overlay)
		}
		return filemerge.MergeJSONObjectsForPath(path, base, withoutClaudeOverlayDeny(overlay))
	}
	permissions, _ := existing["permissions"].(map[string]any)
	existingDeny, hasDeny := permissions["deny"].([]any)
	if _, exists := permissions["deny"]; !exists || !hasDeny {
		if leavingChuckNorris {
			return mergeClaudeCodePermissionsForPath(path, base, overlay)
		}
		return filemerge.MergeJSONObjectsForPath(path, base, withoutClaudeOverlayDeny(overlay))
	}
	deny := anchorStaleClaudeCodeDenyRules(existingDeny)
	owned := map[string]bool{}
	for _, entry := range claudeOverlayDeny() {
		owned[entry] = true
	}
	if leavingChuckNorris {
		present := map[string]bool{}
		for _, entry := range deny {
			if name, ok := entry.(string); ok {
				present[name] = true
			}
		}
		for _, entry := range claudeOverlayDeny() {
			if !present[entry] {
				deny = append(deny, entry)
			}
		}
	} else {
		kept := make([]any, 0, len(deny))
		for _, entry := range deny {
			if name, ok := entry.(string); ok && owned[name] {
				continue
			}
			kept = append(kept, entry)
		}
		deny = kept
	}
	defaults, err := filemerge.UnmarshalJSONObject(overlay)
	if err != nil {
		return nil, err
	}
	if defaultPermissions, ok := defaults["permissions"].(map[string]any); ok {
		defaultPermissions["deny"] = deny
	}
	overlay, err = json.Marshal(defaults)
	if err != nil {
		return nil, err
	}
	return filemerge.MergeJSONObjectsForPath(path, base, overlay)
}

// withoutClaudeOverlayDeny returns the overlay without its deny list, so a
// merge neither seeds nor changes the user's deny entries.
func withoutClaudeOverlayDeny(overlay []byte) []byte {
	defaults, err := filemerge.UnmarshalJSONObject(overlay)
	if err != nil {
		return overlay
	}
	if permissions, ok := defaults["permissions"].(map[string]any); ok {
		delete(permissions, "deny")
	}
	encoded, err := json.Marshal(defaults)
	if err != nil {
		return overlay
	}
	return encoded
}

func anchorStaleClaudeCodeDenyRules(deny []any) []any {
	present := map[string]bool{}
	for _, rule := range deny {
		if name, ok := rule.(string); ok {
			present[name] = true
		}
	}
	anchored := make([]any, 0, len(deny))
	for _, rule := range deny {
		name, _ := rule.(string)
		if replacement, stale := staleClaudeCodeDenyRules[name]; stale {
			if present[replacement] {
				continue
			}
			present[replacement] = true
			rule = replacement
		}
		anchored = append(anchored, rule)
	}
	return anchored
}

func mergeJSONFile(path string, overlay []byte, merge func(string, []byte, []byte) ([]byte, error)) (filemerge.WriteResult, error) {
	baseJSON, err := osReadFile(path)
	if err != nil {
		return filemerge.WriteResult{}, err
	}

	merged, err := merge(path, baseJSON, overlay)
	if err != nil {
		return filemerge.WriteResult{}, err
	}

	return filemerge.WriteFileAtomic(path, merged, filemerge.ExistingFileMode(path, 0o644))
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
