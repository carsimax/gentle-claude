# Organic Driven Development reference

Detail for the protocol in `SKILL.md`. The review lifecycle, the after-commit `review assess` rule and the RDD switch are in the `rdd-review` skill.

### Understanding the request

- Establish the problem, intended outcome, constraints and current evidence before building, with depth matched to uncertainty and consequence rather than a fixed questionnaire. You own product decisions: ask one focused question for a real open one, then wait. Workers return gaps to you instead of assuming.
- If research is declined, continue where it is safe, say what stays unresolved, and pause only the decisions that depend on it.
- For external evidence, use the authorized documentation or web tools, prefer primary sources, attribute material claims, and separate facts from assumptions; if the tools are unavailable, say so. Research is read-only and does not authorize implementation.
- For a high-consequence premise nobody has proven, one scoped read-only challenge is enough: name the premise, the evidence and the consequence. A deterministic failure needs a fix, not a debate.
- Run focused checks while iterating and every applicable full check at closure.

### The feature document

Keep `odd/tasks/<feature-name>.md` (descriptive, filename-safe name) with an Engram copy under topic `odd/<feature-name>/tasks`, scoped to the project. One document per feature, reused and never overwriting another feature. It is the specification subagents read by reference, so its order is fixed, stable content first and the growing log last:

1. A header of two or three lines: objective, branch, delivery strategy, test runner.
2. `## Specs`: numbered `S1`..`Sn` with scope, acceptance criteria and checks. Quote the user's exact strings, error messages, commands and examples verbatim, in the user's language; do not summarize or reword them, do not add requirements the user never asked for, and mark assumptions as assumptions.
3. `## Tasks`: one line per task with a stable ID, linked `S#`, route (inline or delegated), status, and the commit or RED/GREEN evidence.
4. `## Log`: the logbook. `L1` is the user's original request verbatim; later user corrections are appended verbatim with their date, with analysis, rationale for meaningful changes, evidence and next step. Keep routine entries brief.

Changes: a requirement change appends its verbatim Log entry, rewrites only the affected `S#` and reopens only its task. Keep valid completed and unrelated work; add or reopen tasks with a reason. A finding alone does not expand scope, and business scope changes need the user. Check a task off only with observed proof, and record failed, unavailable or skipped checks honestly.

Mirror the full document and its file locator to Engram, not just a summary. The two writes are not atomic: after a partial failure check which applied rather than replaying them. The file is the source, so refresh a differing mirror from it (no comparison scripts), at each task transition and at close. If Engram is unavailable, keep working from the file and mark the mirror pending. If both were edited irreconcilably, keep both and ask only about the real conflict.

To resume, read the saved observation and the task file, reconcile them with current requirements, code and proof, and pass workers the locator, task IDs and linked `S#`. Do not infer the active feature from the newest global memory.

### Task size heuristic

About 400 authored changed lines (additions plus deletions) per task is a planning heuristic, not a cap, trigger or acceptance gate. Prefer the smallest coherent behavior with its tests and docs. If the clear solution is bigger, say why and continue; never trim blank lines or comments, omit tests, add abstractions, or split artificially to hit the number. A user's line limit is a ceiling, not an exact count.

### Test-first policy

When a relevant runnable deterministic test and a clear expected outcome exist, observe RED before implementing, make it GREEN, then refactor while it stays green. Having a test framework is not enough to make this applicable.

- Write one RED test per requested rule.
- For every existing command or option the change touches (anything sharing the code you changed: options, parsers, helpers, validation), add one test proving its previous behavior still holds, and no other cases.
- Before finishing, run a differential check: for each such existing command, run the new or changed input (for example a new option passed to a sibling subcommand) against the previous code (a copy of the base commit in a `mktemp -d` scratch directory, never committed, and committed tests never read git history) and against your change, and compare stdout, stderr and exit code. A difference nobody asked for is a regression: fix it and pin it with a test.
- For passive documentation, an unavailable runner, or no meaningful runnable RED, say why and run proportionate functional or structural checks instead. Never claim RED or GREEN you did not observe or invent a runner.
- Keep scratch state (temporary directories, `HOME`, `TMPDIR`, caches) in a `mktemp -d` directory outside the worktree; if it must be inside, use a git-excluded path and remove it before finishing. Subagents report scratch paths and you remove them.
- Give workers the runner, this policy, and the evidence or exception.

### Delivery

Delivery follows work units. When you create the feature document, forecast the authored changed lines (generated files excluded) from the task list and keep a running count from the work-unit commits. Choose one strategy per feature: `ask-on-risk` (default), `auto-chain`, `single-pr` or `exception-ok`. When the forecast or running count passes about 400 lines, apply it only when the user asks to publish (push or PR), never before a local work-unit commit: `ask-on-risk` asks once for `stacked-to-main` or `feature-branch-chain`, and `auto-chain` asks only when no chain strategy is set and then slices automatically. Cache both choices and record slice boundaries (which commits each pull request holds) in the feature document. Resolve the `work-unit-commits` and `chained-pr` skills by registry name before planning a pull request.
