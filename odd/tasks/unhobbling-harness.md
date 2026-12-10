# unhobbling-harness: measure, then reduce, the structure in gentle-ai's agent harness

Objective: measure and then reduce harness structure (always-loaded prompts, verification and review rituals, mandatory delegation, boosters) per Anthropic's "unhobbling agent harnesses" post, fork only. Branch `feat/unhobbling-harness`.
Delivery: ask-on-risk. Test runner: python3 unittest for `evals/harness`; go test for product code.

## Specs

- S1 Model-in-the-loop harness eval tool: `evals/harness/` (Python 3 stdlib only, outside the Go modules) with `snapshot-home`, `run` and `report` subcommands, a seeded-bug Go fixture (`fixtures/ledger`), tasks `bugfix`, `feature`, `question` with programmatic checkers, and metrics parsed from `claude --output-format stream-json` (cost, turns, duration, tokens, tool calls, subagent spawns). Variants are installed at project level in a throwaway fixture copy; runs never touch the real `~/.gentle-ai` or load the user's `~/.claude/CLAUDE.md`.
- S2 Baseline measurements, static (`/doctor prompt-audit`, `/context`) and behavioral (variants `current` and `none`, several reps per task), recorded before any prompt change.
- S3 (proposed, needs measurement before implementation) Rewrite the always-loaded process text (the ODD protocol block in `internal/components/agentguidance/routing.go:104-130`) as goal + reason + completion criteria; move MUST/CRITICAL boosters to scoped rules; keep numeric evidence budgets.
- S4 (proposed, needs measurement before implementation) Verification and review: keep one independent final verifier for high-risk changes only; drop the every-tier spot check; consolidate review lenses; dedupe the ledger contract copied into each lens.
- S5 (proposed, needs measurement before implementation) Delegation: replace mandatory delegation triggers and the full-delegation COORDINATOR mode with when-to-delegate guidance plus its cost.
- S6 (proposed, needs measurement before implementation) Always-loaded persona/output style and hooks: factual injected context; hard rules move into hooks.
- S7 (proposed, needs measurement before implementation) Propagate the accepted changes to all 12 runtime orchestrators and update the phrase-pinning tests (`orchestrator_evidence_budget_test.go` and others).

## Tasks

- [ ] T1 (S1) eval tool; route delegated (bounded writer); status in-progress; commit pending.
- [ ] T2 (S2) baseline run; route inline by parent; pending.
- [ ] T3 (S3) pending.
- [ ] T4 (S4) pending.
- [ ] T5 (S5) pending.
- [ ] T6 (S6) pending.
- [ ] T7 (S7) pending.

## Log

- L1 (2026-12-10) user: "Quiero que veamos a detalle un plan para mejorar esto de forma integral en todos los componentes de gentle-ia, haz un inventario de todos los compoennetes que aplica, ademas de indagar mas en informacion adicional al blog, ese blog es de confianza y es de la misma anthropic"
- L2 (2026-12-10) user: "Solo en mi fork, hagamos las mediciones correspondientes"
- L3 Evidence. Inventory hotspots: the routing ODD protocol block, the Delegated Verification Gate (`skills/_shared/odd-orchestrator-sections.md:13-47`), the review lenses with a copied 25-line ledger contract, the full-delegation section `internal/components/agentguidance/inject.go:529-536`, and the evidence-budget literals pinned by `internal/assets/orchestrator_evidence_budget_test.go`. Anthropic nuance: one independent final verifier still helps on hard tasks; remove structure one piece at a time and measure each step (cost and score); hard rules belong in hooks.
