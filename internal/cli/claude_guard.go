package cli

import (
	"fmt"
	"io"

	"github.com/carsimax/gentle-claude/v5/internal/components/claudeguard"
)

// RunClaudeGuard dispatches `gentle-claude claude-guard <subcommand>`. The
// pre-tool-use subcommand is the Claude Code PreToolUse hook of the yolo
// permission mode: it reads the hook payload from stdin and never fails on
// its input, so a broken payload cannot break a session.
func RunClaudeGuard(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("claude-guard requires a subcommand; rerun `gentle-claude claude-guard pre-tool-use`")
	}
	switch args[0] {
	case "pre-tool-use":
		return claudeguard.Run(stdin, stdout)
	default:
		return fmt.Errorf("unknown claude-guard subcommand %q; rerun `gentle-claude claude-guard pre-tool-use`", args[0])
	}
}
