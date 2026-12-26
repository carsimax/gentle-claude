# Roadmap: personal Claude-only fork

## Purpose

This is a personal fork. It will become Claude Code-only and eventually be renamed gentle-claude. Its harness will be simplified following Anthropic's "unhobbling agent harnesses" guidance (https://claude.dev/blog/unhobbling-agent-harnesses/). The fork does not track upstream (decision D1).

## Decisions

| ID | Decision | Source | Status |
|---|---|---|---|
| D1 | Fork only, no upstream PRs. | "Solo en mi fork, hagamos las mediciones correspondientes" | decided |
| D2 | Remove all non-Claude runtime support from code, tests and docs. | L4 in [claude-only-fork](tasks/claude-only-fork.md) | decided |
| D3 | Rename depth: option A, brand rename (see below). | "Y vamos con  A. Renombre de marca" | decided: A |
| D4 | Renaming the GitHub repository is a remote action and needs separate explicit authorization. | rule | decided as a rule |
| D5 | Every harness change is measured with `evals/harness` before and after, cost and success, one change at a time. | rule | decided |
| D6 | Remove GGA (Gentleman Guardian Angel) from the fork. | "quita GGA" | decided |

D3 options (A chosen; B is out of scope):

- **A. Brand rename.** Repo, binary `gentle-claude`, module path, docs. Internal identifiers stay: `gentle-ai.*/vN` schema IDs, `<!-- gentle-ai:... -->` managed markers, `~/.gentle-ai`, `GENTLE_AI_HOME`. The live `~/.claude` install keeps being recognized without migration.
- **B. Full rename.** About 9,900 occurrences in 1,750 files. Needs a migration that adopts the files the old install manages, or the hooks, agents and digests in `~/.claude` are orphaned.

## Phases

### Phase 0: measure (done)

- **Goal:** know what the harness costs and what it buys before changing it.
- **Feature:** [unhobbling-harness](tasks/unhobbling-harness.md), tasks T1-T2.
- **Done:** the eval tool (commits 548ecb012 and 1196ceff2), `/context`, and `/doctor prompt-audit`.
- **Done also:** behavioral baseline for all three tasks (bugfix, feature, question), see Baseline below.
- **Evidence:** committed. The eval tool is in 548ecb012 and 1196ceff2, and the baseline tables are in 7f5827c0b (this file and the feature doc).
- **Exit:** baseline for all three tasks with valid success figures. Met.

### Phase 1: Claude-only cut

- **Goal:** remove every non-Claude runtime from code, tests, docs, CI and installers.
- **Feature:** [claude-only-fork](tasks/claude-only-fork.md), steps C0-C6.
- **Scope:** C0 asset-dependency check and baseline snapshot (done), C1 shell and docs (rescoped: no `.upstream/`, the embedded gentle-shell scripts and `internal/shellinstaller` go together), C2 isolated runtime packages, C3 per-runtime branches, C4 adapters and parity tests, C5 CI/release/installers, C6 rename (last).
- **Exit:** `go test ./...` and `go vet ./...` green, and the `~/.claude` output is unchanged against the C0 snapshot (S2).

### Phase 2: rename (option A, per D3)

- **Goal:** present the fork as gentle-claude.
- **Steps:**
  - R1: binary, cmd directory and goreleaser.
  - R2: module path only. The option B items (markers, schemas, state dir, env, migration) are out of scope.
  - R3: docs and README.
- **Note:** the GitHub repository rename falls under D4.
- **Exit:** build, tests and install pass under the new name; existing `~/.claude` install still recognized.

### Phase 3: unhobble the Claude harness (done)

- **Goal:** reduce harness structure, ordered by measured impact, one change per measured step (D5).
- **Feature:** [unhobbling-harness](tasks/unhobbling-harness.md), S3-S6.
- **Steps:**
  - **U1:** make organic the default and replace the full-delegation mandate with when-to-delegate guidance (S5). Measured: full delegation spawns a gentle-ai-worker for a one-line fix.
  - **U2:** fix the contradictions found by prompt-audit.
    - Read-only agents carry a CodeGraph block telling them to run init and sync.
    - review-* agents declare `tools: []`, yet the session lists them with all tools. This is a permission boundary and high risk, so it may jump ahead of the queue.
    - `mem_session_summary` on every "done" contradicts engram.
    - Stale `<available_skills>` text and the "discipline failure" booster.
    - The worker's gentle-pi#661 and `tool_stall_timeout_ms` archaeology.
    - The artifact-language re-verify line in agents without Write.
  - **U3:** rewrite the ODD protocol block (`internal/components/agentguidance/routing.go:104-130`) as goal, reason and completion criteria (S3). In practice this became T8's skill move (the odd-workflow moved out of the always-loaded block).
  - **U4:** verification and review (S4). In practice this is T4/T14.
  - **U5:** persona, output style and hooks (S6), including the skill-registry hook that creates `.atl/` in every repository session. Checked in T22-T24: it is a `UserPromptSubmit` hook, not SessionStart, and it feeds `skill-improver`, the `skill-registry` skill and the delegation skill-path handoff (`_shared/skill-resolver.md`), so it stays.
- **Exit:** each step shows equal or better success at lower cost than the previous step.
- **Outcome (T3-T14, see [unhobbling-harness](tasks/unhobbling-harness.md)):**
  - Minimal CLAUDE.md with skills loaded on demand.
  - Slim Engram block.
  - Persona deduplicated; attribution moved to a setting.
  - odd-workflow trimmed and its trigger narrowed.
  - One reliability lens by default for native review.
  - Related code for changed symbols added to the reviewer context.
  - Key numbers (from that doc's Log): installed CLAUDE.md from about 83 KB to 7.5 KB; median task cost down roughly 40-50% against the original install.
- **Outcome of the follow-up measurements (T15-T21, see the same feature doc, L44-L55):**
  - Hooks: the eval harness now measures the installed hooks. The gentle-claude hooks cost nothing measurable on `feature` (-3% cost); the Engram plugin hooks add about 6.5% cost and 2 turns.
  - Review stop hook: it never blocked on medium-risk work (0 blocks in 6 runs; `review_due` was false, `under_budget`). A block needs a high-risk candidate.
  - Resource signals: a prompt prefix with a budget cut cost 14-35% and turns up to 60% on `feature` and `multi-feature`, with no success loss (n=3).
  - Trap tasks: `hard-invariant` (small fixture) and `deep-invariant` (54 files, 12 packages, invariant two directories away) with held-out tests. No arm failed a trap (0/12 lean runs), because the model greps for the changed symbol anyway.
  - Shipped: "Aim for the smallest sufficient work: read the callers of whatever you change, make the edits, run the tests once, and stop." is the first bullet of `### Work approach` in the minimal guidance. In the installed `CLAUDE.md` it saves about 6% cost (`multi-feature`, n=3), much less than as a prefix.
  - Rejected: a `UserPromptSubmit` hook injecting the same budget line each turn showed no measurable gain over the shipped line (+10%, -6% and 0% cost on three tasks, all ranges overlapping), so it was not built.
- **Outcome of T26 (gentle-shell's Controlled Engineering writer section, same feature doc, L60):** rejected. On Opus 5.6 (n=3, four tasks) it cut added code but not cost (-1% to +7%), and one of its 12 runs made `SaveFile` replace a symlink, which no control run did. The verifier section was not measured.
- **Outcome of T27 (gentle-shell's verifier `missing input` check, same feature doc, L61):** rejected. With an incomplete handoff the current verifier still probed and reported both planted defects (6/6 runs); with the check it returned without verifying (3/3). One task, 1-2 reps per cell.
- **Real install (2026-12-14):**
  - Backup: `~/gentle-backups/pre-gentle-claude-20261213-231145.tar.gz` (78 MB; `~/.claude` without `projects/` and `security/`, plus `~/.gentle-ai`).
  - `go install ./cmd/gentle-claude`: version 5.2.1-0.20261214050334-d20c6c32993b.
  - Rehearsal: sync ran first against a scratch copy of HOME; `doctor` was healthy.
  - Real `gentle-claude sync`: all components synced; `doctor` reports 8 passed, 0 failed.
  - `~/.claude/CLAUDE.md` went from 75,823 to 7,524 bytes.
  - Hooks now call `gentle-claude`; `settings.json` has `attribution {commit:"", pr:""}`; MCP servers unchanged.
  - The old `gentle-ai` binary is still in `~/go/bin`.

### Phase 4: maintenance

- Re-measure on each new model generation.
- Prune regularly.
- Run `/doctor prompt-audit` after each phase.

## Baseline

Phase 0 behavioral baseline: claude-opus-5-5, 3 reps, medians.

| task | variant | success | cost | duration | input tokens | subagents |
|---|---|---|---|---|---|---|
| bugfix | current | 100% | $0.455 | 24.0s | 242k | 1 |
| bugfix | organic | 100% | $0.330 | 9.2s | 189k | 0 |
| bugfix | none | 100% | $0.097 | 8.5s | 82k | 0 |
| feature | current | 100% | $0.589 | 58.1s | 253k | 1 |
| feature | organic | 100% | $0.492 | 42.7s | 399k | 0 |
| feature | none | 100% | $0.184 | 32.7s | 108k | 0 |
| question | current | 100% | $0.356 | 15.5s | 193k | 0 |
| question | organic | 100% | $0.360 | 17.7s | 194k | 0 |
| question | none | 100% | $0.124 | 16.4s | 84k | 0 |

Static: CLAUDE.md is 24.1k tokens loaded every request, and `/doctor prompt-audit` reported 11 findings.

Interpretation:

- On these three tasks the installed harness costs about 2.7x to 4.7x the no-harness run, with no success gain.
- Full-delegation mode adds one gentle-ai-worker spawn on implementation tasks and is the slowest variant.
- The organic variant used the most input tokens and turns on the feature task.
- The gentle-ai SessionStart hook created `.atl/` in every harness run.
- Caveat: these are easy tasks, so success saturates at 100% (a ceiling effect). Harder tasks now exist (`shared-helper`, `multi-feature`, `hard-invariant`, `deep-invariant`), but Opus 5.5 passed all of them under every variant, including no harness. None discriminates, so the value of review or verification structure on hard work is still unmeasured, and the high-risk review machinery was only probed (L41), not measured against a trap that the model fails.

## How to measure

See [evals/harness/README.md](../evals/harness/README.md) for the full commands. In short:

```text
# copy the installed harness into a variant dir, plus a MANIFEST of digests
python3 -I evals/harness/harness_eval.py snapshot-home --out <dir>

# run tasks per variant (an empty dir is the no-harness baseline)
python3 -I evals/harness/harness_eval.py run --variant current=<dir> --variant none=<empty dir> --tasks all --reps 3 --model claude-opus-5-5 --out <results.jsonl>

# cost and success table against the baseline variant
python3 -I evals/harness/harness_eval.py report --in <results.jsonl> --baseline none
```
