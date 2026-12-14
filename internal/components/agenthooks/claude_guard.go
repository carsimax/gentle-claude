package agenthooks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/carsimax/gentle-claude/v5/internal/agents"
	"github.com/carsimax/gentle-claude/v5/internal/components/filemerge"
	"github.com/carsimax/gentle-claude/v5/internal/model"
)

// ClaudeGuardCommand is the bare-name form of the PreToolUse hook command of
// the yolo permission mode. It is only used when no absolute binary path can
// be resolved, and it is what earlier versions installed.
const ClaudeGuardCommand = "gentle-claude claude-guard pre-tool-use"

const claudeGuardCommandSuffix = "claude-guard pre-tool-use"

// guardBinaryPath resolves the gentle-claude binary the hook should run. A
// bare name fails open when the hook shell's PATH lacks gentle-claude, so
// prefer an absolute path: the stable PATH entry (for example a
// package-manager symlink), else the running executable. The older
// `gentle-ai` name is still accepted as a compatibility alias. Tests replace
// it.
var guardBinaryPath = func() string {
	return resolveGuardBinary(exec.LookPath, os.Executable)
}

// guardBinaryNames lists the executable names IsClaudeGuardCommand
// recognizes, preferred name first.
var guardBinaryNames = []string{"gentle-claude", "gentle-ai"}

func isGuardBinaryBase(base string) bool {
	for _, name := range guardBinaryNames {
		if base == name || base == name+".exe" {
			return true
		}
	}
	return false
}

func resolveGuardBinary(lookPath func(string) (string, error), executable func() (string, error)) string {
	for _, name := range guardBinaryNames {
		if found, err := lookPath(name); err == nil {
			if abs, err := filepath.Abs(found); err == nil {
				return abs
			}
		}
	}
	// Only record a name IsClaudeGuardCommand can recognize again later.
	if exe, err := executable(); err == nil && isGuardBinaryBase(filepath.Base(exe)) {
		return exe
	}
	return ""
}

// claudeGuardCommand builds the hook command recorded at sync time.
func claudeGuardCommand() string {
	bin := guardBinaryPath()
	if bin == "" {
		return ClaudeGuardCommand
	}
	if !safeShellWord.MatchString(bin) {
		bin = "'" + strings.ReplaceAll(bin, "'", `'\''`) + "'"
	}
	return bin + " " + claudeGuardCommandSuffix
}

var safeShellWord = regexp.MustCompile(`^[A-Za-z0-9_./+@%:,=-]+$`)

// IsClaudeGuardCommand reports whether command is exactly
// `<exe> claude-guard pre-tool-use` where <exe>, once unquoted (bare,
// single-quoted or the older double-quoted form), is a gentle-claude binary or its gentle-ai alias.
// Wrappers, other binaries and extra arguments never match, so user hooks
// are left alone.
func IsClaudeGuardCommand(command string) bool {
	exe, ok := strings.CutSuffix(command, " "+claudeGuardCommandSuffix)
	if !ok {
		return false
	}
	path, ok := unquoteShellWord(exe)
	if !ok {
		return false
	}
	base := path[strings.LastIndexAny(path, `/\`)+1:]
	return isGuardBinaryBase(base)
}

// unquoteShellWord decodes one POSIX shell word made of bare, single-quoted
// and double-quoted parts. It reports false for anything that is not a
// single word (unquoted whitespace or an unterminated quote).
func unquoteShellWord(word string) (string, bool) {
	var out strings.Builder
	runes := []rune(word)
	for i := 0; i < len(runes); i++ {
		switch c := runes[i]; c {
		case '\'':
			end := i + 1
			for end < len(runes) && runes[end] != '\'' {
				end++
			}
			if end == len(runes) {
				return "", false
			}
			out.WriteString(string(runes[i+1 : end]))
			i = end
		case '"':
			i++
			for ; i < len(runes) && runes[i] != '"'; i++ {
				if runes[i] == '\\' && i+1 < len(runes) && strings.ContainsRune("\"\\$`", runes[i+1]) {
					i++
				}
				out.WriteRune(runes[i])
			}
			if i == len(runes) {
				return "", false
			}
		case '\\':
			if i+1 == len(runes) {
				return "", false
			}
			i++
			out.WriteRune(runes[i])
		case ' ', '\t':
			return "", false
		default:
			out.WriteRune(c)
		}
	}
	return out.String(), out.Len() > 0
}

// SetClaudeGuardHook adds (enabled) or removes (disabled) the yolo guard hook
// entry in hooks.PreToolUse of the Claude Code settings. Adding is idempotent;
// removing deletes exactly the guard command, then a matcher group and a
// PreToolUse list it leaves empty, and keeps every other hook. Removing
// never creates a missing settings file. Other agents are a no-op.
func SetClaudeGuardHook(homeDir string, adapter agents.Adapter, enabled bool) (Result, error) {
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
	} else if !enabled {
		return Result{}, nil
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
	rawList, exists := hooks["PreToolUse"]
	list, ok := rawList.([]any)
	if exists && !ok {
		return Result{}, fmt.Errorf("Claude settings %q has unsupported hooks.PreToolUse shape: want array", path)
	}
	if enabled {
		command := claudeGuardCommand()
		if existing := claudeGuardHookCommands(list); len(existing) == 1 && existing[0] == command {
			return Result{Files: []string{path}}, nil
		}
		// Replace any other form (bare name, old path) with exactly one entry.
		kept, _ := withoutClaudeGuardHook(list)
		hook := map[string]any{"type": "command", "command": command, "timeout": 10}
		hooks["PreToolUse"] = append(kept, map[string]any{"matcher": "Bash", "hooks": []any{hook}})
	} else {
		kept, removed := withoutClaudeGuardHook(list)
		if !removed {
			return Result{Files: []string{path}}, nil
		}
		if len(kept) == 0 {
			delete(hooks, "PreToolUse")
		} else {
			hooks["PreToolUse"] = kept
		}
	}
	out, err := encodeHookSettings(data, root, hooks)
	if err != nil {
		return Result{}, fmt.Errorf("rewrite Claude settings %q: %w", path, err)
	}
	wr, err := filemerge.WriteFileAtomic(path, out, filemerge.ExistingFileMode(path, 0o644))
	if err != nil {
		return Result{}, err
	}
	return Result{Changed: wr.Changed, Files: []string{path}}, nil
}

func withoutClaudeGuardHook(groups []any) ([]any, bool) {
	removed := false
	kept := make([]any, 0, len(groups))
	for _, group := range groups {
		entry, ok := group.(map[string]any)
		hooks, hasHooks := entry["hooks"].([]any)
		if !ok || !hasHooks {
			kept = append(kept, group)
			continue
		}
		remaining := make([]any, 0, len(hooks))
		for _, hook := range hooks {
			if h, ok := hook.(map[string]any); ok && IsClaudeGuardCommand(guardCommandOf(h)) {
				removed = true
				continue
			}
			remaining = append(remaining, hook)
		}
		if len(remaining) == len(hooks) {
			kept = append(kept, group)
			continue
		}
		if len(remaining) == 0 {
			continue
		}
		entry["hooks"] = remaining
		kept = append(kept, entry)
	}
	return kept, removed
}

func claudeGuardHookCommands(groups []any) []string {
	var commands []string
	for _, group := range groups {
		entry, _ := group.(map[string]any)
		hooks, _ := entry["hooks"].([]any)
		for _, hook := range hooks {
			if h, ok := hook.(map[string]any); ok {
				if command, _ := h["command"].(string); IsClaudeGuardCommand(command) {
					commands = append(commands, command)
				}
			}
		}
	}
	return commands
}

func guardCommandOf(hook map[string]any) string {
	command, _ := hook["command"].(string)
	return command
}
