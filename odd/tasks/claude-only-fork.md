# claude-only-fork: remove all non-Claude runtime support

Objective: remove non-Claude runtime support from code, tests and docs; Claude behavior and the installed `~/.claude` output stay byte-identical. Branch `feat/claude-only` (to be cut later from feat/unhobbling-harness or main, parent decides).
Delivery: ask-on-risk. Test runner: `go test ./...` plus `go vet ./...`.

## Specs

- S1 Quote (L4): "En paralelo quiero que este fork sea algo 100% dedicaco a claude, incluso renombrarlo como gentle-claude, es de uso personal por ende para mi va ser mas facil solo dejar a nivel codigo, test y documentacion solo el harness de claude, mi plan es quitar completamernte el soporte de otros agentes de codigo". Runtimes to remove: opencode, kilocode, gemini-cli, cursor, vscode-copilot, codex, antigravity, windsurf, kimi, qwen-code, kiro-ide, openclaw, pi (gentle-pi and gentle-shell), trae-ide, hermes, conductor, github-copilot-cli, generic, gga.
- S2 Claude invariance: installing or syncing into a fake HOME produces the same `~/.claude` files as before the cut, compared by `evals/harness/harness_eval.py snapshot-home` MANIFEST digests or an equivalent tree hash, and all Claude tests stay green.
  - Intended deltas: every cut step must pass `scripts/claude-invariance-snapshot.sh --check`. A failing check is accepted only when every differing line is an intended delta listed in this document for that step; in that case the step regenerates the baseline in the same commit and logs the delta.
- S3 Tests and docs for removed runtimes are removed, not skipped. Parity tests whose only purpose is cross-runtime parity are deleted or reduced to Claude.
- S4 CI, release and installer build and test only Claude.
- S5 The rename is brand rename option A (D3 in `odd/ROADMAP.md`): repo, binary `gentle-claude`, module path, docs. Internal identifiers stay: `gentle-ai.*/vN` schema IDs, `<!-- gentle-ai:... -->` managed markers, `~/.gentle-ai`, `GENTLE_AI_HOME`. The live `~/.claude` install keeps being recognized without migration.

### KEEP list (C0 findings)

Assets the Claude path consumes even though they sit in generic or other-runtime places. The cut must keep or move them.

- `internal/assets/generic/agent-language-contract.md` and `generic/remote-authorization-contract.md`, injected into every Claude native agent (`internal/components/reviewassets/install.go:290-291`, `agentguidance/remote_authorization.go:14`).
- `generic/persona-neutral.md` (`persona/inject.go:711`) and `generic/persona-gentleman.md` plus `opencode/persona-gentleman.md`, used by the legacy-persona strip path (`persona/inject.go:599-606`).
- `skills/_shared/*`, installed wholesale (`assets/shared_skill_files.go:22`, `skills/support.go:53-72`); `odd-orchestrator-sections.md` is render source (`agentguidance/orchestrator.go:31`).
- The engram helpers on the Claude/default branches (`engram/inject.go`: `engramOverlayJSON` default branch, `stableEngramCommand*`, `existingMergedEngramCommand` default branch, `isStandardAgent`, `buildSeparateMCPContent`, the legacy-Claude cleanup helpers; `engram/setup.go` `SetupAgentSlug` and `ShouldAttemptSetup`).
- The Claude entries in `legacyassets` (`claude_hook.go`, `claudeSDDWorkflowKey`, the `testdata/*/claude-*` files). The digest tables are not partitioned per agent, so prune them carefully, because uninstall of OLD Claude installs must keep working.
- The Claude entries in `capabilitymanifest`, the `agenthooks` Claude files and `skill_registry.go`, and `internal/assets/assets.go` `go:embed` (trim it together with the deletions).
- `contracts/review-integration/v2/schemas/opencode-provider-role.schema.json` and the OpenCode transport constants in `cli/review_transport_capability.go` stay until the digest-pinned contract test `cli/review_provider_artifact_contract_test.go` is reworked in C3.
- Premise correction (C3): `persona.isExactLegacyPersonaAsset`/`stripExactLegacyPersonaAsset` and `internal/assets/opencode/persona-gentleman.md` never ran on the Claude path. Their only callers were the OpenCode and Codex branches; Claude uses `filemerge.StripLegacyPersonaBlock`. They are now unused, so they moved to the C4 removal targets (the `opencode/persona-gentleman.md` mention in the persona KEEP item above no longer applies).
- `legacyassets/opencode_{sdd_digests,settings}.go` stay for now: `uninstall/retired_sdd.go` and the `scripts/gen-sdd-agent-digests` generator use them. Deferred to C4.

## Tasks

- [x] C0 (S2) route: explore + delegated writer. Done. Verified that Claude consumes assets named after other runtimes; see the KEEP list under Specs. Evidence: invariance snapshot commit ec4e38b39, RDD review approved and acknowledged, baseline at `odd/evidence/claude-invariance-baseline.txt` (44 entries).
- [x] C1 (S1, S3) route pending. Rescoped (L5): `.upstream/` is not part of the repository (git-excluded via `.git/info/exclude`, 0 tracked files), so there is nothing to commit-remove there. The gentle-shell scripts are `go:embed`-ed (`scripts/runtime_helpers.go:8`, `scripts/user_helpers.go:13`, `scripts/user_windows_helpers.go:12`) and imported by `internal/shellinstaller`. C1 must therefore remove, together in one buildable change: `e2e/shell-*`, the shell workflows, the gentle-shell scripts and their embedding helpers, `internal/shellinstaller`, `internal/cli/shell_install*`, `internal/app/shell_install_pty_linux_test.go`, the `internal/tui/shell_*` and `tui/screens/shell_*` files, and the non-Claude docs. Done. Route: delegated writer. Commit 14ad1e9df. Evidence: independent verifier PASS on S1, S2 and S3, all 7 probes; probes pinned as regression tests in `internal/tui/welcome_route_probe_test.go`, `internal/app/shell_command_removed_test.go` and `cmd/gentle-ai/main_exit_test.go`. Native RDD review: unavailable. START returned the typed failure `lens_context_budget_exceeded` ("The candidate's complete reviewer evidence exceeds the native context budget, so no review authority was created"). The candidate is a 95.7k-line deletion. No review authority was created and no PASS is claimed.
- [x] C2 (S1, S3) route: delegated writer; the parent performed the deletions with git rm. Done in commits ea8a61cd9 (slice A) and f0ec5a198 (slice B). Evidence: see L8 and L9. The isolated packages not removed here are deferred to C3 (below). Remove the isolated runtime packages `internal/opencode`, the `opencode*` components, `antigravityrules`, `geminimodules`, `gga`, and `communitytool/pi_codegraph.go`. GGA removal (D6, L6) is part of C2: component `gga`, `internal/components/gga`, `internal/assets/gga`. Note: removing GGA from the fork does not uninstall the user's machine copy (`/opt/homebrew/bin/gga` 2.10.1, `~/.config/gga`); that cleanup is a separate user decision.
- [x] C3 (S1, S3) route: delegated writers in 3 waves plus one correction batch; the parent ran the deletions with `git rm`. Done. Commits: `36cdf5fef` wave 1 (leaf components), `8f0e8692d` wave 2 (cli, tui, app, uninstall/upgrade and the review transport), `bd9f634b8` wave 3 (OpenCode family packages and runtime shims), `62df27563` verifier blocker fixes. Evidence: see L11-L15. Scope: remove the per-runtime branches in `internal/cli` (run, sync, validate, review transports for OpenCode, Codex and Pi), `tui`, `uninstall`, `engram`, `persona`, `permissions`, `mcp`, `telemetry` and `agentbuilder`. TUI risk: trimming `catalog.AllAgents()` can change Claude's default selection (`tui/model.go:4483-4488`).
  - Targets deferred from C2 to C3:
    - `internal/opencode`: imported by the KEEP item `internal/cli/review_transport_capability.go:15` and others.
    - `opencodedefault`: carries the agentguidance OpenCode settings overlay.
    - `opencodeagents`: about 450 lines in `cli/run.go`.
    - `opencoderuntimeplugins`.
    - `communitytool/pi_codegraph.go`: `communitytool/tool.go` mixes Pi in.
    - `scripts/opencode_v2_loopback.py`: used by `review_opencode_v2_host_e2e_test.go`.
- [ ] C4 (S1, S3) route pending. Remove the `internal/agents/<rt>` adapters and `internal/assets/<rt>`, shrink `internal/model/types.go` and `internal/agents/factory.go`, and prune the parity tests.
  - Targets added from C3:
    - the `internal/agents/capabilitymanifest` non-Claude entries (the adapters call `MustForAgent` with their own ID, so they go together);
    - the `legacyassets/opencode_*` files plus `scripts/gen-sdd-agent-digests/opencode.go`;
    - the unused persona legacy-strip helpers (`isExactLegacyPersonaAsset`, `stripExactLegacyPersonaAsset`) and `internal/assets/opencode/persona-gentleman.md`;
    - `internal/agents/pi/config_dir.go`;
    - `app/isolation_env.go` and `testenv/isolate.go` (Pi/OpenCode env);
    - a retired-agent filter for persisted scope IDs (`agents/discovery.go:106` returns them unfiltered);
    - `install --agent opencode --dry-run` still shows a plan until the catalog is trimmed;
    - the TUI agent screen still lists all agents.
- [ ] C5 (S4) route pending. Switch CI, goreleaser and the install scripts to Claude-only, and regenerate the dead-code and refusal ratchet baselines and the generated digests.
  - Targets added from C3:
    - `bench/journeys_captured_provider_validator.go:192` and `bench/journeys_issue_3065.go:232` still call `review opencode-transport`;
    - `bench/journeys_issue_3043.go:34` still passes `--opencode-background-subagents=on`;
    - `bench/axis_model_picker.go` and `ci.yml` still call `bench-model-picker`; its fixture was deleted;
    - the `scripts/crosslane` host drivers;
    - `scripts/test-opencode-v2-contracts.sh` and `scripts/cross-lane-battery.sh`;
    - `ci.yml`: the OpenCode install and the `real_agent_e2e` lines, plus lines 26-42, 209-222 and 496;
    - regenerate `.deadcode-baseline.txt` with `scripts/deadcode-ratchet.sh`;
    - `docs/non-interactive.md` and `docs/usage.md`;
    - `.github/ISSUE_TEMPLATE/*`;
    - a separate dependency commit for `go mod tidy`, because `github.com/BurntSushi/toml` is now unused.
  - add a CI step running scripts/claude-invariance-snapshot.sh --check
- [ ] C6 (S5) route pending. The rename (option A); unblocked, runs last after C0-C5.

  - How to check invariance (C0 baseline, S2): `scripts/claude-invariance-snapshot.sh --check odd/evidence/claude-invariance-baseline.txt` must exit 0 with no diff after every cut step (C1-C5). It builds the binary, installs and syncs claude-code into a throwaway fake HOME (env cleared with `env -i`, so the real `~/.claude` and `~/.gentle-ai` are never touched) and compares the sha256/mode manifest of 44 rendered files. Run it without arguments to print a fresh manifest, add `--keep` to keep the temp dir. Seeded (documented in the script): a minimal state with `claude_phase_assignments` and the codegraph community-tool selection, a stub `codegraph` binary, a stub `engram` binary, and the codegraph MCP entry in `.claude.json`. Not covered: `state.json` and backups (volatile), the engram protocol text in CLAUDE.md (written from the real engram), and upstream-codegraph or user-owned settings.json content (prompt-hook, `mcp__codegraph__*`, plugins, Orca hooks). Against the live `~/.claude`, the 11 agents and the output style match byte for byte. Only a deliberate, reviewed change to Claude output may regenerate the baseline.
  - Intended deltas known so far (S2):
    - C2/C4: removing `skills/_shared/review-ledger-contract-pi.md` drops `.claude/skills/_shared/review-ledger-contract-pi.md`.
    - GGA removal (C2) drops `.config/gga/AGENTS.md`, `.config/gga/config` and `.local/share/gga/lib/pr_mode.sh`.
    - The `opencode-gentle-logo` component removal is expected to have no Claude files; verify.

## Log

- L1 (2026-12-10) user: "En paralelo quiero que este fork sea algo 100% dedicaco a claude, incluso renombrarlo como gentle-claude, es de uso personal por ende para mi va ser mas facil solo dejar a nivel codigo, test y documentacion solo el harness de claude, mi plan es quitar completamernte el soporte de otros agentes de codigo"
- L2 (2026-12-10) user: "yo digo que documentes todo el roadmap para que vayamos en orden"
- L3 Mapping evidence: 18 agent IDs at `internal/model/types.go:57-77`; `.upstream` at about 496k lines; about 100-150k other non-Claude lines, mostly tests; 304 files reference non-Claude agent constants; the natural cut order is C0 to C6 above; the fork will no longer merge upstream changes.
- L4 (2026-12-10) user decision on D3: "Y vamos con  A. Renombre de marca"
- L5 C0 evidence: the snapshot reproduces the live agents and output style byte for byte; only the engram-protocol block in CLAUDE.md differs, because of the installed engram version. The KEEP list is recorded under Specs. C1 is rescoped because `.upstream/` is untracked and git-excluded, and the gentle-shell scripts are embedded and imported by `internal/shellinstaller`.
- L6 (2026-12-10) user: "quita GGA"
- C1 evidence (writer, uncommitted): removed internal/shellinstaller, shell-install files in cli/app/tui/screens, e2e/shell-* plus shell-only e2e tests, 4 shell workflows, gentle-shell scripts (incl. native carrier zip and Windows provision tests), gentle-shell and non-Claude runtime docs; unwired `gentle-ai shell`, TUI shell screen and welcome hero. Build/vet (host, windows, linux) green; invariance check exit 0 (44 identical); go test failures only pre-existing (reviewassets ownership_reuse, update release_security bash 3.2) plus internal/cli exceeding the default 10m timeout (passes in 924s with -timeout 30m).
- L7 C1 verifier evidence: independent verifier PASSED S1, S2 and S3 (all 7 probes). 86 packages ok. The pre-existing failures in `internal/components/reviewassets` `TestOwnershipReuseRejectsLedgerWithoutMutation/hash_number` and the `internal/update` release-script, linker-key and SignPath-fixture tests also fail on 459a54bed. `internal/cli` takes about 15 minutes on both trees. Native RDD review unavailable: START returned `lens_context_budget_exceeded` (95.7k-line deletion), so no review authority was created and no PASS is claimed. Leftovers deferred: the README Gentle Shell benchmark paragraph; `docs/agents.md` and `docs/intended-usage.md` Pi/OpenCode text; the `scripts/opencode_v2_loopback.py:13` stale link (C2); a CI invariance step (C5).
- C2 evidence (writer, uncommitted, partial): GGA and the `opencode-gentle-logo` component are cut from the component registry, catalog, presets, planner, install and sync pipelines, uninstall, upgrade, doctor, update registry, backup roots (a retired `legacyGGAConfigDir` stays so old manifests restore), docs and e2e; `internal/state` now filters the retired `gga` and `opencode-gentle-logo` IDs from persisted selections so a legacy state.json still syncs. The Gemini CLI modules and Antigravity rules steps are removed from the install and sync pipelines. The `uninstall opencode-plugin` command is removed. Invariance baseline regenerated: the diff is exactly the three GGA files (44 to 41 entries). Deferred to C3/C4: `internal/opencode`, `opencodeagents`, `opencodedefault`, `opencoderuntimeplugins`, `communitytool/pi_codegraph.go`, plus the `OpenCodePluginGentleLogo` constant until the packages are deleted. The writer cannot delete files, so the parent performs the slice A and slice B deletions and applies the post-B patch.
- L8 C2 verifier evidence: independent verifier PASSED S1, S2 and S3 and all 8 probes over commits ea8a61cd9 and f0ec5a198. Invariance baseline 44 -> 41 entries, with exactly the 3 GGA files removed. The probes are now regression tests: `internal/app/retired_components_test.go` and `internal/model/presets_retired_test.go`.
- L9 C2 native RDD review unavailable: START for the range 8160b1439..HEAD returned `lens_context_budget_exceeded`, no review authority was created, and no PASS is claimed.
- L10 C2 advisories: legacy GGA files are no longer removed by uninstall (consistent with the GGA note); gga stays listed in state.json after sync until a re-install, the same as the legacy `sdd` handling; `PRD.md` and `.github/ISSUE_TEMPLATE/*` still mention GGA (C5).
- L11 C3 wave sizes: wave 1 (`36cdf5fef`) -23.8k lines; wave 2 (`8f0e8692d`) -51.9k lines; wave 3 (`bd9f634b8`) -21.7k lines.
- L12 C3 checks after each wave: the invariance check passes with 41 entries; the full suite shows only the 3 failures that already fail on base (reviewassets hash_number, plus the internal/update release-script and linker-key tests); the dry-run binary differential against `36cdf5fef` matches for the Claude install, sync, minimal, full-gentleman and uninstall runs. The only CLI surface diffs are intended: removed flags `--opencode-background-subagents`, `--pi-background-subagents` and `--pi-exclude-package`; removed verb `review opencode-transport`; removed help sections "PI ENGRAM", "OPENCODE REFERENCES" and `GENTLE_AI_PI_CONFIG_DIR`.
- L13 C3 intended behavior changes: the TUI first-install default now selects claude-code only; `state.json` no longer records the Kiro, Codex, Background and Pi fields; `providercontractbundle` and `reviewerprovider` declare claude-code only; the opencode-provider-role schema was removed and the other contracts are byte-identical; `scripts/test-review-contract-package.sh` was fixed for `consent-v4`, a mismatch already present at HEAD.
- L14 C3 independent verifier: the first pass passed probes 1-10 except 3 blockers. B1 (S2): doctor's engram check broke on a legacy `.codex/config.toml`. B2 (S1): `install --agent pi` and `install --agent conductor` succeeded as silent no-ops. B3 (S2): `GENTLE_AI_ENGRAM_SETUP_MODE=opencode` ran Claude setup. All three were fixed in `62df27563` with RED-first tests. The parent recheck passed: retired agents exit 1 with `unsupported runtime: only claude-code is supported`, and no state is written.
- L15 C3 native RDD review: unavailable for the waves because of `lens_context_budget_exceeded` (verifier-only policy, per the user's choice). `62df27563` was assessed as medium/under_budget.
- L16 C3 advisories: legacy `uninstall --all` leaves Codex/OpenCode managed files behind, the same pattern as GGA; a persisted-state sync with codex or opencode and no `--agent` is not blocked, which the C4 discovery filter covers.
