package persona

import (
	"encoding/json"

	"github.com/carsimax/gentle-claude/v5/internal/components/filemerge"
)

// attributionKeys are the Claude Code `attribution` settings gentle-ai blanks so
// commits and pull requests carry no Co-Authored-By trailer or "Generated with"
// line. The object form is used on purpose: `attribution: false` needs
// Claude Code v2.1.281+, and older versions skip the whole settings file.
var attributionKeys = []string{"commit", "pr"}

// attributionOverlayJSON returns the overlay that blanks any attribution key
// the user has not set to a value of their own, or nil when there is nothing to
// add. A user-set non-empty value, or an `attribution` that is not an object,
// is left untouched. Malformed settings yield nil so the caller never
// overwrites a file it cannot parse.
func attributionOverlayJSON(existing []byte) []byte {
	root := map[string]any{}
	if len(existing) > 0 {
		if err := json.Unmarshal(filemergeStripBOM(existing), &root); err != nil {
			return nil
		}
	}

	current := map[string]any{}
	if raw, present := root["attribution"]; present {
		obj, ok := raw.(map[string]any)
		if !ok {
			return nil
		}
		current = obj
	}

	add := map[string]any{}
	for _, key := range attributionKeys {
		if _, set := current[key]; !set {
			add[key] = ""
		}
	}
	if len(add) == 0 {
		return nil
	}

	encoded, err := json.Marshal(map[string]any{"attribution": add})
	if err != nil {
		return nil
	}
	return encoded
}

func filemergeStripBOM(raw []byte) []byte {
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		return raw[3:]
	}
	return raw
}

// mergeAttribution blanks the Claude Code attribution settings in the file at
// path while preserving every value the user already set.
func mergeAttribution(path string) (filemerge.WriteResult, error) {
	existing, err := osReadFile(path)
	if err != nil {
		return filemerge.WriteResult{}, err
	}
	overlay := attributionOverlayJSON(existing)
	if overlay == nil {
		return filemerge.WriteResult{}, nil
	}
	return mergeJSONFile(path, overlay)
}
