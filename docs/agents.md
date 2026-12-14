# Supported Agents

> [!NOTE]
> These docs track `main`, which may include unreleased changes. For the latest release, see the [v4.0.0 docs](https://github.com/Gentleman-Programming/gentle-ai/tree/v4.0.0/docs).

← [Back to README](../README.md)

Gentle Claude configures agents you already have; it does not install an AI agent for you. ODD is the development workflow; for Claude Code it lives in the on-demand `odd-workflow` and `rdd-review` skills, not in an always-loaded orchestrator. Capabilities and delegation primitives depend on the client. [Usage](usage.md) covers installation and sync.

| Agent | ID | Integration notes |
| --- | --- | --- |
| <a id="claude-code"></a>Claude Code | `claude-code` | Task subagents, MCP, skills, output styles, skill-registry and review hooks |

## Agent guidance and ownership

Gentle Claude installs or refreshes managed guidance, skills, and the ODD and Judgment Day agents for Claude Code. `gentle-claude install --scope=workspace` places supported agent-scoped files in the project instead of the global agent configuration, while global-only settings remain global.

Delegated work stays focused: the parent supplies task context and exact relevant skill paths, then checks the outcome. Native availability does not grant permission for extra writes. Native review runs its own in-process, tool-free reviewer, so no `review-*` agent files are installed. Sync removes the ones an earlier install wrote when the ownership ledger proves they are unedited; an edited copy stays. RDD runs only under the user-owned switch and candidate consent when applicable.

## Client-specific details

- **Claude Code:** native Task subagents (including the managed `gentle-ai-explore`, `gentle-ai-worker`, and `gentle-ai-verify` ODD agents), skill-registry startup hook, and managed review/telemetry hooks. Review authority remains native, not a hook-generated approval.

Model assignment applies to the generic and review roles, not a formal development-phase matrix. Use the TUI **Configure Models** screen to inspect available roles, including Judgment Day review roles. Strict TDD is an independently configured ODD mode, not inferred from the presence of tests. ODD Explorer, Worker, and Verify are worker classes. Claude Code installs them as `gentle-ai-explore`, `gentle-ai-worker`, and `gentle-ai-verify` in `~/.claude/agents/` with the selected model and effort in their frontmatter. General delegation applies only to roles without their own assignment. For example, with General delegation set to `opus`/`low`, unassigned `odd-verify` gets `opus`/`low`; `odd-explorer` set to `haiku`/`default` keeps `haiku` and omits `effort`. Also omit `effort` if the Agent tool doesn't offer it. Claude Code can also run in full delegation mode: `gentle-claude install` or `gentle-claude sync` with `--orchestrator-mode full-delegation` appends one short section to the installed `CLAUDE.md` (under 900 bytes) that makes the orchestrator coordinate while every repository change goes to a bounded `gentle-ai-worker` agent, with `gentle-ai-explore` and `gentle-ai-verify` for read-only mapping and independent checks; the mode is saved, `--orchestrator-mode organic` removes the section and restores the default, and in the TUI the **Claude Code settings** entry on the welcome menu has an **Orchestrator mode** row for it. Measure it on your own work before adopting it: delegation adds worker launches, and earlier measurements showed higher cost on small tasks. The same **Claude Code settings** entry also sets the Claude permission mode (`yolo`, `super-yolo` by default, or `chuck-norris`), a global setting applied by a Claude-only sync; see [Claude permission modes](claude-permission-modes.md). Run `gentle-claude doctor` for read-only installation diagnostics and `gentle-claude sync --dry-run` to preview managed updates. Uninstall previews and backs up managed configuration; it must preserve unrelated user files. [Full CLI guidance](usage.md#cli-commands).
