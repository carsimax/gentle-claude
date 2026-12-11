# Claude Code permission modes

Gentle Claude configures Claude Code permissions in one of three modes. The mode is a
global setting written to `~/.claude/settings.json`; it is not per session or per
project.

| Mode | What it does |
| --- | --- |
| `super-yolo` (default) | `defaultMode: bypassPermissions` plus the Gentle Claude deny list (catastrophic `rm`, `.env`, SSH, cloud credentials, keychains, `*.pem`, `*.key`, `secrets/`). This is the behavior of every earlier release; existing installs see no change. |
| `yolo` | Everything in `super-yolo`, plus a `PreToolUse` hook (matcher `Bash`) that runs `gentle-claude claude-guard pre-tool-use` and asks or denies recognized destructive commands. |
| `chuck-norris` | `bypassPermissions` with none of the Gentle Claude deny entries and no guard hook. Entries you added yourself stay. |

## Choosing a mode

```bash
gentle-claude install --permission-mode yolo
gentle-claude sync --permission-mode chuck-norris
gentle-claude sync                       # keeps the saved mode
```

An explicit `--permission-mode` applies the permissions component for that run
even if the preset or `--include-permissions` does not include it. The mode is
saved as `claude_permission_mode` in the install state; `super-yolo` is the
default and is not stored. Invalid values are rejected before any file is written.

Switching modes:

- Leaving `chuck-norris` re-adds the missing Gentle Claude deny entries (union, no
  duplicates; your own entries are kept).
- Anything other than `yolo` removes exactly the guard hook entry and keeps every
  other hook. `gentle-claude uninstall` also removes it.

## What the `yolo` guard decides

The guard reads the Claude Code hook payload and answers with a
`permissionDecision` of `ask` (Claude prompts you) or `deny` (the command is
blocked). Anything it does not recognize produces no output, so Claude proceeds
normally. Malformed input never breaks a session.

`ask`:

- recursive `rm` (`-r`, `-R`, `-rf`, `--recursive`), also behind `sudo`, `doas`, `timeout`, `xargs`, `bash -c`, command substitution and `find -exec`/`-execdir`
- `find ... -delete`
- a script piped or fed by here-document into `sh`, `bash` or `zsh` (its content is not inspected)
- SQL `DROP`, `TRUNCATE`, and `DELETE FROM` without `WHERE` run through `psql`, `mysql`, `mariadb` or `sqlite3`
- `git branch -D`, `git checkout -- ...`, `git restore`, `git stash drop|clear`
- `npm|pnpm|yarn publish`

`deny`:

- `git reset --hard`
- `git clean -f` (any forced clean)
- force push: `--force`, `-f`, `--force-with-lease`, or a `+ref` refspec

Ordinary commits, non-force pushes and PR creation pass, and here-document bodies fed to data commands such as `cat` are not treated as commands. A deny in any part of a
compound command wins over an ask.

## The hook's binary path

When `gentle-claude sync` or `install` adds the `yolo` hook, it records the absolute path of the gentle-claude binary (the one found on `PATH`, else the running executable), single-quoted for the shell when it contains anything beyond letters, digits and `_./+@%:,=-`. A bare name would silently stop guarding whenever the hook shell's `PATH` lacks gentle-claude. Running sync again replaces an older bare-name or other-path entry with exactly one entry for the current path. If you move or remove the binary, the guard is disabled silently, because Claude Code treats a failing hook as non-blocking; re-run `gentle-claude sync` after moving it. Only a command that is exactly `<gentle-claude binary> claude-guard pre-tool-use` is managed; wrappers such as `env` or `nice`, other binaries and extra arguments are treated as your own hooks and are never touched.

## Limits

- The setting is global: it applies to every Claude Code session and project on the machine, not one session.
- Claude Code keeps its own safety net for catastrophic `rm` even in `chuck-norris`.
- `chuck-norris` exposes `.env` files, SSH keys and cloud credentials to the agent, because the deny entries that protected them are gone.
- A payload too large to read (over 1 MiB) is asked about rather than waved through.
- The guard is lexical: it splits commands on `&&`, `||`, `;`, `|` and newlines and inspects words. It is not a sandbox; indirection such as scripts, variables or encoded commands is not analyzed.
