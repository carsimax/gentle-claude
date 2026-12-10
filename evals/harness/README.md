# Harness eval

Measures what a Claude Code harness variant (CLAUDE.md, agents, output styles,
hooks) costs and whether it still gets the job done. Each run executes a task
from `tasks.json` against a throwaway copy of `fixtures/ledger` and records
success (task checker), cost, turns, duration, tokens, tool calls and subagent
spawns, taken from `claude --output-format stream-json`.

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

Raw streams are saved to `raw/` beside the results file. `--keep` keeps the
temp fixtures and prints their paths.

## Isolation and side effects

- The variant is installed at project level inside the temp fixture; claude
  runs with `--setting-sources project,local --strict-mcp-config`, so your
  `~/.claude/CLAUDE.md` and MCP servers are not loaded. OAuth auth still works.
- `GENTLE_AI_HOME` points to a per-run scratch dir; `CLAUDE_CODE*` and
  `CLAUDECODE` env vars are stripped from the child.
- `snapshot-home` reads only CLAUDE.md, agents/*.md, output-styles/*.md and
  the `outputStyle` and gentle-ai hooks from settings.json. Nothing else.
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
