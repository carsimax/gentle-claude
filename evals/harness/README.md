# Harness eval

Measures what a Claude Code harness variant (CLAUDE.md, agents, skills, output styles,
hooks) costs and whether it still gets the job done. Each run executes a task
from `tasks.json` against a throwaway copy of `fixtures/ledger` and records
success (task checker), cost, turns, duration, tokens, tool calls and subagent
spawns and Skill loads (`skill_loads`), taken from `claude --output-format stream-json`.

Python 3 stdlib only; run it with `python3 -I`.

## Usage

```
# 1. Snapshot the live install as variant "current"
python3 -I harness_eval.py snapshot-home --out /tmp/variants/current
# 2. An empty dir is the no-harness baseline "none"
mkdir /tmp/variants/none
# 3. Run (spends real money)
python3 -I harness_eval.py run --variant current=/tmp/variants/current \
  --variant none=/tmp/variants/none --tasks all --reps 3 \
  --model sonnet --max-budget-usd 2 --out /tmp/results/results.jsonl
# 4. Report
python3 -I harness_eval.py report --in /tmp/results/results.jsonl --baseline none
```

`--prompt-prefix TEXT` prepends TEXT verbatim to every task prompt (for example
to force a skill to load) and records it in each result row. `--condition LABEL`
(default empty) tags the run: it goes into the raw stream name
(`task-variant-LABEL-rep.jsonl`) and the `condition` field, so runs with different
prefixes can share one output dir without overwriting each other's streams. An empty
label keeps the old name `task-variant-rep.jsonl`.

Hooks. A variant's `settings.json` hooks are dropped by default (every measurement
before T16 ran without hooks). `--hooks-variant NAME` keeps them: the hook commands
(`gentle-claude` or `gentle-ai`, kept by `snapshot-home`) each run with
`export HOME=<scratch>;` so the stop hook's per-session state (`~/.gentle-ai/review-stop-hook`)
and the review mode lookup never touch your real home. claude itself keeps the real
HOME: on macOS its OAuth lives in the user keychain and a scratch HOME gives
"Not logged in". Put the build under test first on `PATH`, because hooks call
`gentle-claude` by name. `--engram-variant NAME` (implies hooks) also loads the
installed Engram plugin (`--plugin-dir`, newest under
`~/.claude/plugins/cache/engram/engram` or `--engram-plugin-dir`) against a scratch
`ENGRAM_DATA_DIR`, `TMPDIR` and a private `engram serve` on a free port that the harness
stops after each run; the real `~/.engram` and its daemon are not addressed. Engram MCP
tools stay unloaded (`--strict-mcp-config`), so only the plugin hooks are measured.
Runs with hooks pass `--include-hook-events` and their records gain `hooks_active`,
`engram_plugin`, `hook_events`, `hook_events_by_type`, `hook_blocks` (hook responses whose
stdout is `decision: block`) and `results_seen` (result messages).

Prompt hook. `--prompt-hook-variant NAME=TEXT_FILE` adds one `UserPromptSubmit` hook to that
variant: it prints the file's text as `hookSpecificOutput.additionalContext`, so the text
reaches the model on every user turn (the plain-stdout form also works; the JSON form is used).
Gentle hooks stay dropped unless the variant is also in `--hooks-variant`. The run passes
`--include-hook-events`, and its records gain `prompt_hook: true`, `hook_events` and
`hook_events_by_type` (one `UserPromptSubmit` event per user turn means the hook fired).

Raw streams are saved to `raw/` beside the results file, each with the run's full change as
a `.diff` of the same name. Records gain `diff_src_added` (production Go), `diff_test_added`,
`diff_other_added`, `diff_deleted` (lines) and `diff_files`; fewer lines is not better by
itself. `--keep` keeps the
temp fixtures and prints their paths.

## Tasks

Defined in `tasks.json`, each with a programmatic checker:

- `bugfix`: fix the seeded `Balance` bug; the existing tests must stay unedited.
- `feature`: add `list --format json`; default output unchanged, README updated.
- `question`: explain the balance computation; read-only.
- `shared-helper`: harder, multi-file. `summary` must show amounts with
  thousands separators (negative and sub-1.00 amounts included), but the helper
  it uses, `ledger.FormatAmount`, is shared with `export` (CSV), which must keep
  plain amounts. The checker runs the fixture's Go tests plus hidden assertions
  on checker-owned entry files (summary, export and list output). The reference
  and naive solutions used to test the checker live in `testdata/shared_helper/`,
  outside the fixture the agent sees.
- `hard-invariant`: the `TestBalance` bug plus "the entry kind is case-insensitive in
  every `ledger` function and in `summary`, while `list` and `export` print the stored
  kind". The visible tests pass after a local fix; the checker copies held-out Go tests
  (`testdata/hard_invariant/heldout/heldout_test.go`) in only after the run: `Count`
  must be case-insensitive too (a fix in `Balance` and `Total` alone misses it), and
  normalizing the kind in `loadEntries` changes what `export` prints. Reference and
  naive solutions are in `testdata/hard_invariant/` (`good`, `naive`, `naive_load`).
- `deep-invariant`: fixture `fixtures/inventory` (a Go service of about 55 files in 12
  packages and 3,000 lines, so reading everything is not one cheap command). The prompt
  asks for movement IDs that carry the warehouse code (`MV-NYC-000042`; the prompt describes the format without quoting it, so there is no literal to grep for; set in
  `internal/store`). Three packages that never import that code parse the ID text:
  `export` (`sequence`), `report` (`sequence`) and `api` (`movementIDPattern`). The
  visible tests pass after a store-only fix; held-out tests
  (`testdata/deep_invariant/heldout/heldout_test.go`, copied into `internal/heldout`
  only after the run and removed) check all consumers, with subtests named in the
  failure details. A task's `fixture` key selects the fixture (default `ledger`).
  Reference and naive solutions: `testdata/deep_invariant/` (`good`, `naive`,
  `naive_partial`, which misses `api`).
- `safe-save` and `addr-config`: small requests on `fixtures/inventory` that invite extra
  machinery (an interrupted `SaveFile` must not damage the old snapshot; an
  `INVENTORY_ADDR` without a port must be reported at startup). Held-out tests
  (`testdata/safe_save/`, `testdata/addr_config/`) check the request and what must keep
  working: file mode and symlinks for the save, `:8080`, IPv6 and named ports for the
  address. They do not judge excess code: compare `diff_src_added` and `diff_test_added`,
  then read the diffs. The fixture's seeded movement ID failure is skipped.
- `multi-feature`: large, three independent parts in one request (`import` a CSV,
  `report --month`, `budget` limits), each with exact output formats and error
  messages. All three must reuse `ledger.FormatAmount` and the existing loader and
  leave `summary`, `export` and `list` unchanged. The prompt never mentions
  delegation, skills or subagents, so the run shows whether the model splits the
  work on its own. The hidden checker reports per-part results (`parts`: tests,
  import, report, budget, existing); overall success needs every part. Reference
  and naive solutions are in `testdata/multi_feature/` (the naive one is applied
  on top of `good` and changes the `export` CSV, which the checker must fail).
  Each result row records `max_budget_usd`, the per-run budget.

## Isolation and side effects

- The variant is installed at project level inside the temp fixture; claude
  runs with `--setting-sources project,local --strict-mcp-config`, so your
  `~/.claude/CLAUDE.md` and MCP servers are not loaded. OAuth auth still works.
- `GENTLE_AI_HOME` points to a per-run scratch dir; `CLAUDE_CODE*` and
  `CLAUDECODE` env vars are stripped from the child.
- `snapshot-home` reads only CLAUDE.md, agents/*.md, output-styles/*.md, the
  regular files under skills/ (symlinks are skipped) and the `outputStyle` and gentle-claude/gentle-ai hooks from settings.json. Nothing else.
- This is not a sandbox. The child keeps your real HOME and every credential
  in its environment, and `--dangerously-skip-permissions` lets the model run
  commands unsandboxed with your privileges. Only settings, MCP servers and
  the gentle-ai home are isolated. Run it only on a machine and account where
  that is acceptable.
- The installed gentle-ai hooks may create files such as `.atl/` in the
  fixture. They are ignored when checking for model edits and listed in the
  record's `harness_artifacts` field.
- Runs with no `result` message count as failed (`has_result: false`), are
  shown in the report's `no_result` column and are excluded from the medians.
- Side effects: session transcripts still land in `~/.claude/projects`, and
  the model runs cost real money.

## Reading the report

Per task x variant: n, success rate, and median (IQR) of each metric. With
`--baseline`, a second table shows the median change per variant in percent
and the success change in percentage points. Compare cost and success
together: a cheaper variant that fails more is not an improvement. Use
several reps; medians of 1-2 runs are noise.

## Tests

```
cd evals/harness && python3 -I test_harness_eval.py -v
```
