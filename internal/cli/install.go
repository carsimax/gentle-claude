package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/carsimax/gentle-claude/v5/internal/model"
)

type InstallFlags struct {
	Agents     []string
	Components []string
	Skills     []string
	Persona    string
	Preset     string
	SDDMode    string
	Scope      string
	Channel    string
	DryRun     bool

	ForceCommunityTools bool

	// ClaudeOrchestratorMode is the validated --orchestrator-mode value
	// ("" when the flag was not passed).
	ClaudeOrchestratorMode string

	// ClaudePermissionMode is the validated --permission-mode value
	// ("" when the flag was not passed).
	ClaudePermissionMode string
}

const installChannelHelp = "Gentle AI channel: stable (default), beta, or nightly (alias for beta) — env: GENTLE_AI_CHANNEL"

func PrintInstallHelp(w io.Writer) {
	fmt.Fprint(w, `USAGE
  gentle-claude install [flags]

FLAGS
  --agent, --agents <list>           Agents to install
  --component, --components <list>   Components to install
  --skill, --skills <list>           Skills to install (requires skills in the resolved plan)
  --persona <name>                   Persona to apply (requires persona in the resolved plan, except custom)
  --preset <name>                    Preset to apply
  --scope global|workspace           Install scope (env: GENTLE_AI_INSTALL_SCOPE)
  --channel stable|beta|nightly      Release channel; nightly is an alias for beta (env: GENTLE_AI_CHANNEL)
  --force-community-tools            Reinstall the selected community tools at @latest and re-run their reconcile
                                     even when the installed CLI is already current and reconciled; nothing is uninstalled first
  --claude-orchestrator-modules      Deprecated and ignored: the orchestrator is one minimal block, and install and
                                     sync retire any module pilot under ~/.claude/gentle-ai/orchestrator/
  --orchestrator-mode organic|full-delegation
                                     Claude Code workflow mode (default organic; saved in state, sync keeps it)
                                     full-delegation adds a short section that routes repository changes to gentle-ai-worker
  --permission-mode yolo|super-yolo|chuck-norris
                                     Claude Code permission mode (default super-yolo; saved in state, sync keeps it)
                                     yolo adds a destructive-command guard; chuck-norris removes the gentle-ai deny list
                                     an explicit value applies the permissions component for this run
  --dry-run                          Preview plan without executing
  --help, -h                         Show this help

ISOLATED INSTALLS (absolute paths; all unset by default)
  GENTLE_AI_HOME=<dir>               Gentle AI state, backups and telemetry state instead of ~/.gentle-ai
  GENTLE_AI_ENGRAM_BIN=<file>        Use this Engram executable: no brew, download, go install or PATH change,
                                     and dependency detection runs no git, curl, node, npm, brew or go command

ORPHAN MODIFIERS
  Rerun gentle-claude install with the required consumer added to your existing
  component list, or remove the modifier. Components are not added automatically.
`)
}

func ParseInstallFlags(args []string) (InstallFlags, error) {
	var opts InstallFlags
	orchestratorModeSet := false
	var claudeOrchestratorModules bool
	permissionModeSet := false

	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	fs.SetOutput(ioDiscard{})
	registerListFlag(fs, "agent", &opts.Agents)
	registerListFlag(fs, "agents", &opts.Agents)
	registerListFlag(fs, "component", &opts.Components)
	registerListFlag(fs, "components", &opts.Components)
	registerListFlag(fs, "skill", &opts.Skills)
	registerListFlag(fs, "skills", &opts.Skills)
	fs.StringVar(&opts.Persona, "persona", "", "persona to apply")
	fs.StringVar(&opts.Preset, "preset", "", "preset to apply")
	fs.StringVar(&opts.Scope, "scope", "", "install scope: global (default) or workspace — env: GENTLE_AI_INSTALL_SCOPE")
	fs.StringVar(&opts.Channel, "channel", "", installChannelHelp)
	fs.StringVar(&opts.ClaudeOrchestratorMode, "orchestrator-mode", "", "--orchestrator-mode organic|full-delegation; Claude Code orchestrator workflow mode (saved in state)")
	fs.StringVar(&opts.ClaudePermissionMode, "permission-mode", "", "--permission-mode yolo|super-yolo|chuck-norris; Claude Code permission mode (saved in state)")
	fs.BoolVar(&claudeOrchestratorModules, "claude-orchestrator-modules", false, "deprecated and ignored: the orchestrator is now one minimal block and an install retires any module pilot")
	fs.BoolVar(&opts.ForceCommunityTools, "force-community-tools", false, "reinstall the selected community tools at @latest and re-run their reconcile even when the installed CLI is current")
	fs.BoolVar(&opts.DryRun, "dry-run", false, "preview plan without executing")

	if err := fs.Parse(args); err != nil {
		return InstallFlags{}, err
	}

	if fs.NArg() > 0 {
		return InstallFlags{}, fmt.Errorf("unexpected install argument %q", fs.Arg(0))
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "orchestrator-mode":
			orchestratorModeSet = true
		case "permission-mode":
			permissionModeSet = true
		}
	})
	if orchestratorModeSet {
		if _, err := model.ParseClaudeOrchestratorMode(opts.ClaudeOrchestratorMode); err != nil {
			return InstallFlags{}, err
		}
	}
	if claudeOrchestratorModules {
		warnDeprecatedClaudeOrchestratorModules()
	}

	if permissionModeSet {
		if _, err := model.ParseClaudePermissionMode(opts.ClaudePermissionMode); err != nil {
			return InstallFlags{}, err
		}
	}

	return opts, nil
}

type csvListFlag struct {
	values *[]string
}

func (f csvListFlag) String() string {
	if f.values == nil {
		return ""
	}

	return strings.Join(*f.values, ",")
}

func (f csvListFlag) Set(value string) error {
	for _, part := range strings.Split(value, ",") {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		*f.values = append(*f.values, item)
	}

	return nil
}

func registerListFlag(fs *flag.FlagSet, name string, values *[]string) {
	fs.Var(csvListFlag{values: values}, name, "comma-separated list")
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) {
	return len(p), nil
}
