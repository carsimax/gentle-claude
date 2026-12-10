# claude-only-fork: remove all non-Claude runtime support

Objective: remove non-Claude runtime support from code, tests and docs; Claude behavior and the installed `~/.claude` output stay byte-identical. Branch `feat/claude-only` (to be cut later from feat/unhobbling-harness or main, parent decides).
Delivery: ask-on-risk. Test runner: `go test ./...` plus `go vet ./...`.

## Specs

- S1 Quote (L4): "En paralelo quiero que este fork sea algo 100% dedicaco a claude, incluso renombrarlo como gentle-claude, es de uso personal por ende para mi va ser mas facil solo dejar a nivel codigo, test y documentacion solo el harness de claude, mi plan es quitar completamernte el soporte de otros agentes de codigo". Runtimes to remove: opencode, kilocode, gemini-cli, cursor, vscode-copilot, codex, antigravity, windsurf, kimi, qwen-code, kiro-ide, openclaw, pi (gentle-pi and gentle-shell), trae-ide, hermes, conductor, github-copilot-cli, generic, gga.
- S2 Claude invariance: installing or syncing into a fake HOME produces the same `~/.claude` files as before the cut, compared by `evals/harness/harness_eval.py snapshot-home` MANIFEST digests or an equivalent tree hash, and all Claude tests stay green.
- S3 Tests and docs for removed runtimes are removed, not skipped. Parity tests whose only purpose is cross-runtime parity are deleted or reduced to Claude.
- S4 CI, release and installer build and test only Claude.
- S5 The rename is brand rename option A (D3 in `odd/ROADMAP.md`): repo, binary `gentle-claude`, module path, docs. Internal identifiers stay: `gentle-ai.*/vN` schema IDs, `<!-- gentle-ai:... -->` managed markers, `~/.gentle-ai`, `GENTLE_AI_HOME`. The live `~/.claude` install keeps being recognized without migration.

## Tasks

- [ ] C0 (S2) route pending. Before any deletion, verify that Claude does not consume assets named after other runtimes: `internal/assets/generic/*` through persona and agentguidance fallbacks, `skills/_shared/*`, `review-ledger-contract-pi.md`, engram's shared injection path, and `legacyassets` used by uninstall of old installs. Also capture the S2 baseline snapshot.
- [ ] C1 (S1, S3) route pending. Remove `.upstream/gentle-shell`, `e2e/shell-*`, the shell workflows, the gentle-shell scripts, and the non-Claude docs.
- [ ] C2 (S1, S3) route pending. Remove the isolated runtime packages `internal/opencode`, the `opencode*` components, `antigravityrules`, `geminimodules`, `gga`, and `communitytool/pi_codegraph.go`.
- [ ] C3 (S1, S3) route pending. Remove the per-runtime branches in `internal/cli` (run, sync, validate, review transports for OpenCode, Codex and Pi), `tui`, `uninstall`, `engram`, `persona`, `permissions`, `mcp`, `telemetry` and `agentbuilder`.
- [ ] C4 (S1, S3) route pending. Remove the `internal/agents/<rt>` adapters and `internal/assets/<rt>`, shrink `internal/model/types.go` and `internal/agents/factory.go`, and prune the parity tests.
- [ ] C5 (S4) route pending. Switch CI, goreleaser and the install scripts to Claude-only, and regenerate the dead-code and refusal ratchet baselines and the generated digests.
- [ ] C6 (S5) route pending. The rename (option A); unblocked, runs last after C0-C5.

  - How to check invariance (C0 baseline, S2): `scripts/claude-invariance-snapshot.sh --check odd/evidence/claude-invariance-baseline.txt` must exit 0 with no diff after every cut step (C1-C5). It builds the binary, installs and syncs claude-code into a throwaway fake HOME (env cleared with `env -i`, so the real `~/.claude` and `~/.gentle-ai` are never touched) and compares the sha256/mode manifest of 44 rendered files. Run it without arguments to print a fresh manifest, add `--keep` to keep the temp dir. Seeded (documented in the script): a minimal state with `claude_phase_assignments` and the codegraph community-tool selection, a stub `codegraph` binary, a stub `engram` binary, and the codegraph MCP entry in `.claude.json`. Not covered: `state.json` and backups (volatile), the engram protocol text in CLAUDE.md (written from the real engram), and upstream-codegraph or user-owned settings.json content (prompt-hook, `mcp__codegraph__*`, plugins, Orca hooks). Against the live `~/.claude`, the 11 agents and the output style match byte for byte. Only a deliberate, reviewed change to Claude output may regenerate the baseline.

## Log

- L1 (2026-12-10) user: "En paralelo quiero que este fork sea algo 100% dedicaco a claude, incluso renombrarlo como gentle-claude, es de uso personal por ende para mi va ser mas facil solo dejar a nivel codigo, test y documentacion solo el harness de claude, mi plan es quitar completamernte el soporte de otros agentes de codigo"
- L2 (2026-12-10) user: "yo digo que documentes todo el roadmap para que vayamos en orden"
- L3 Mapping evidence: 18 agent IDs at `internal/model/types.go:57-77`; `.upstream` at about 496k lines; about 100-150k other non-Claude lines, mostly tests; 304 files reference non-Claude agent constants; the natural cut order is C0 to C6 above; the fork will no longer merge upstream changes.
- L4 (2026-12-10) user decision on D3: "Y vamos con  A. Renombre de marca"