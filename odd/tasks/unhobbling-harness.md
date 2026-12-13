# unhobbling-harness: measure, then reduce, the structure in gentle-ai's agent harness

Objective: measure and then reduce harness structure (always-loaded prompts, verification and review rituals, mandatory delegation, boosters) per Anthropic's "unhobbling agent harnesses" post, fork only. Branch `feat/unhobbling-harness`.
Delivery: ask-on-risk. Test runner: python3 unittest for `evals/harness`; go test for product code.

## Specs

- S1 Model-in-the-loop harness eval tool: `evals/harness/` (Python 3 stdlib only, outside the Go modules) with `snapshot-home`, `run` and `report` subcommands, a seeded-bug Go fixture (`fixtures/ledger`), tasks `bugfix`, `feature`, `question` with programmatic checkers, and metrics parsed from `claude --output-format stream-json` (cost, turns, duration, tokens, tool calls, subagent spawns). Variants are installed at project level in a throwaway fixture copy; runs never touch the real `~/.gentle-ai` or load the user's `~/.claude/CLAUDE.md`.
- S2 Baseline measurements, static (`/doctor prompt-audit`, `/context`) and behavioral (variants `current` and `none`, several reps per task), recorded before any prompt change.
- S3 (proposed, needs measurement before implementation) Rewrite the always-loaded process text (the ODD protocol block in `internal/components/agentguidance/routing.go:104-130`) as goal + reason + completion criteria; move MUST/CRITICAL boosters to scoped rules; turn numeric evidence budgets into when-to-delegate heuristics or remove them.
- S4 (proposed, needs measurement before implementation) Verification and review: keep one independent final verifier for high-risk changes only; drop the every-tier spot check; consolidate review lenses; dedupe the ledger contract copied into each lens.
- S5 (proposed, needs measurement before implementation) Delegation: replace mandatory delegation triggers and the full-delegation COORDINATOR mode with when-to-delegate guidance plus its cost.
- S6 (proposed, needs measurement before implementation) Always-loaded persona/output style and hooks: factual injected context; hard rules move into hooks.
- S7 (superseded by `odd/tasks/claude-only-fork.md`) Propagate the accepted changes to all 12 runtime orchestrators and update the phrase-pinning tests (`orchestrator_evidence_budget_test.go` and others). Superseded because there will be no other runtimes to propagate to.

## Tasks

- [x] T1 (S1) eval tool; route delegated (bounded writer); done; commits 548ecb012 and 1196ceff2.
- [x] T2 (S2) baseline run; route inline by parent; done. Static and behavioral baselines recorded (see `odd/ROADMAP.md` Baseline); evidence commit pending.
- [ ] T3 (S3) pending.
- [ ] T4 (S4) pending.
- [ ] T5 (S5) route: delegated writer; U1 removes the full-delegation mode (measured first). In progress.
- [ ] T6 (S6) pending.
- [-] T7 (S7) dropped: superseded by `odd/tasks/claude-only-fork.md`; there will be no other runtimes to propagate to.

## Log

- L1 (2026-12-10) user: "Quiero que veamos a detalle un plan para mejorar esto de forma integral en todos los componentes de gentle-ia, haz un inventario de todos los compoennetes que aplica, ademas de indagar mas en informacion adicional al blog, ese blog es de confianza y es de la misma anthropic"
- L2 (2026-12-10) user: "Solo en mi fork, hagamos las mediciones correspondientes"
- L3 Evidence. Inventory hotspots: the routing ODD protocol block, the Delegated Verification Gate (`skills/_shared/odd-orchestrator-sections.md:13-47`), the review lenses with a copied 25-line ledger contract, the full-delegation section `internal/components/agentguidance/inject.go:529-536`, and the evidence-budget literals pinned by `internal/assets/orchestrator_evidence_budget_test.go`. Anthropic nuance: one independent final verifier still helps on hard tasks; remove structure one piece at a time and measure each step (cost and score); hard rules belong in hooks.
- L4 (2026-12-10) user: "En paralelo quiero que este fork sea algo 100% dedicaco a claude, incluso renombrarlo como gentle-claude, es de uso personal por ende para mi va ser mas facil solo dejar a nivel codigo, test y documentacion solo el harness de claude, mi plan es quitar completamernte el soporte de otros agentes de codigo"
- L5 (2026-12-10) user: "yo digo que documentes todo el roadmap para que vayamos en orden"
- L6 Evidence (claude-opus-5-5, 3 reps, median). Bugfix: current $0.455, 24.0s, 242k input tokens, 1 subagent; organic $0.330, 9.2s, 189k, 0; none $0.097, 8.5s, 82k, 0; all 100% success. `/doctor prompt-audit` reported 11 findings; top 3: read-only agents carry a CodeGraph block telling them to run init and sync; review-* agents declare `tools: []` yet the session lists them with all tools; `mem_session_summary` on every "done" contradicts engram. `/context`: CLAUDE.md is 24.1k tokens loaded every request. The gentle-ai SessionStart hook creates `.atl/` in sessions. See `odd/ROADMAP.md`.
- L7 (2026-12-10) user decision on D3 (see `odd/tasks/claude-only-fork.md`): "Y vamos con  A. Renombre de marca"
- L8 Baseline complete (claude-opus-5-5, 3 reps, medians): the full 9-row table is in `odd/ROADMAP.md`. The installed harness costs about 2.7x to 4.7x the no-harness run with no success gain on these easy tasks (ceiling effect); Phase 3 needs a harder task before cutting review or verification structure.
- L9 (2026-12-12) user: "si sigue con la fase 3"
- L10 (2026-12-12) user decision on U1 (full-delegation mode): "Eliminar el modo (Recommended)"
- L11 Evidence U1 (fresh fork installs; claude-opus-5-5; 3 reps; medians; 100% success in both variants). Bugfix: full-delegation $0.4922 vs organic $0.3695 (+33%); 21.9s vs 11.1s; 1 vs 0 subagents. Feature: $0.5679 vs $0.4629 (+23%); 47.6s vs 32.3s; 1 vs 0 subagents. Question: $0.3843 vs $0.3790 (+1%); 0 vs 0 subagents. CLAUDE.md 85,217 vs 83,752 bytes. Results file: `odd/evidence/u1-fd-vs-organic.jsonl`.
- L12 Flag decision for U1: `--orchestrator-mode` stays on `install` and `sync` as a deprecated no-op (accepts `organic` and `full-delegation`, warns once on stderr, rejects any other value); `claude_orchestrator_mode` in `state.json` is read leniently, ignored everywhere, and dropped on the next state write.
- L13 U1 verifier verdict (f86f697ea): no blockers. S5's U1 part is met; S1/S2 evidence reproduces the L11 medians exactly. Probes: an old full-delegation install migrates with user content kept and an idempotent sync; the deprecated flag warns once and gives identical trees; an older binary reads the new state; invariance shows only the 3 intended deltas. The two regression tests were added (`TestLegacyFullDelegationMigrationPreservesUserContentAndIsIdempotent`, `TestOrchestratorModeInvalidValueDoesNotMutateAndRepeatWarnsOnce`). Advisory: the delegation-trigger half of S5 stays open, so T5 stays open. A workspace-scope sync does not rewrite global state, which is consistent with L12.
