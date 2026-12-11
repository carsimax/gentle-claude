package agenthooks

import (
	"fmt"
	"os"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/components/filemerge"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// InstallRetainedClaudeHooks installs review and telemetry hooks independently of SDD.
func InstallRetainedClaudeHooks(homeDir string, adapter agents.Adapter) (Result, error) {
	if adapter.Agent() != model.AgentClaudeCode {
		return Result{}, nil
	}
	path := adapter.SettingsPath(homeDir)
	if path == "" {
		return Result{}, nil
	}
	var data []byte
	info, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return Result{}, err
	}
	if err == nil {
		if !info.Mode().IsRegular() {
			return Result{}, fmt.Errorf("hook settings %q is not a regular file", path)
		}
		if data, err = os.ReadFile(path); err != nil {
			return Result{}, err
		}
	}
	root, err := decodeHookSettings(data)
	if err != nil {
		return Result{}, fmt.Errorf("parse Claude settings %q: %w", path, err)
	}
	raw, exists := root["hooks"]
	hooks, ok := raw.(map[string]any)
	if exists && !ok {
		return Result{}, fmt.Errorf("Claude settings %q has unsupported hooks shape: want object", path)
	}
	if !ok {
		hooks = map[string]any{}
	}
	// Earlier releases installed the same hooks under the gentle-ai name.
	// Drop those exact commands so a sync leaves one entry per hook.
	legacyCommands := map[string]bool{
		fmt.Sprintf("gentle-ai review stop-hook --agent %s", adapter.Agent()): true,
		"gentle-ai telemetry runtime claude --json":                           true,
	}
	command := fmt.Sprintf("gentle-claude review stop-hook --agent %s", adapter.Agent())
	entries := []struct {
		key, matcher, command string
		timeout               int
		async                 bool
	}{
		{"Stop", "", command, 60, false},
		{"SessionEnd", "", command, 30, false},
		{"SessionStart", "startup|resume|clear|compact", command, 30, false},
		{"SubagentStop", "", "gentle-claude telemetry runtime claude --json", 5, true},
		{"Stop", "", "gentle-claude telemetry runtime claude --json", 5, true},
	}
	changed := false
	for _, e := range entries {
		raw, exists := hooks[e.key]
		list, ok := raw.([]any)
		if exists && !ok {
			return Result{}, fmt.Errorf("Claude settings %q has unsupported hooks.%s shape: want array", path, e.key)
		}
		if pruned, did := pruneClaudeHookCommands(list, legacyCommands); did {
			list, changed = pruned, true
			if len(list) == 0 {
				delete(hooks, e.key)
			} else {
				hooks[e.key] = list
			}
		}
		if claudeHookListContains(list, e.command) {
			continue
		}
		hook := map[string]any{"type": "command", "command": e.command, "timeout": e.timeout}
		if e.async {
			hook["async"] = true
		}
		hooks[e.key] = append(list, map[string]any{"matcher": e.matcher, "hooks": []any{hook}})
		changed = true
	}
	if !changed {
		return Result{Files: []string{path}}, nil
	}
	out, err := encodeHookSettings(data, root, hooks)
	if err != nil {
		return Result{}, fmt.Errorf("rewrite Claude settings %q: %w", path, err)
	}
	wr, err := filemerge.WriteFileAtomic(path, out, 0644)
	if err != nil {
		return Result{}, err
	}
	return Result{Changed: wr.Changed, Files: []string{path}}, nil
}

// pruneClaudeHookCommands removes the hooks whose command is in commands,
// keeps every other hook and drops only the matcher groups it empties.
func pruneClaudeHookCommands(entries []any, commands map[string]bool) ([]any, bool) {
	var kept []any
	changed := false
	for _, entry := range entries {
		item, ok := entry.(map[string]any)
		hooks, hasHooks := item["hooks"].([]any)
		if !ok || !hasHooks {
			kept = append(kept, entry)
			continue
		}
		var remaining []any
		for _, hook := range hooks {
			if h, ok := hook.(map[string]any); ok {
				if command, _ := h["command"].(string); commands[command] {
					changed = true
					continue
				}
			}
			remaining = append(remaining, hook)
		}
		if len(remaining) == len(hooks) {
			kept = append(kept, entry)
			continue
		}
		if len(remaining) == 0 {
			continue
		}
		copyItem := make(map[string]any, len(item))
		for k, v := range item {
			copyItem[k] = v
		}
		copyItem["hooks"] = remaining
		kept = append(kept, copyItem)
	}
	return kept, changed
}

func claudeHookListContains(entries []any, command string) bool {
	for _, entry := range entries {
		item, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		hooks, ok := item["hooks"].([]any)
		if !ok {
			continue
		}
		for _, hook := range hooks {
			h, ok := hook.(map[string]any)
			if ok && h["command"] == command {
				return true
			}
		}
	}
	return false
}
