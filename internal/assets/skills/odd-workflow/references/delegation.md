# Delegation, edit surfaces and verification

Read before launching a subagent. Delegation is a tool with a price, not a default.

### When to delegate

Every subagent costs about one to two minutes reading before it acts, its context is separate from yours, and its handoff loses detail. Work inline unless the delegation buys something back:

- **Context.** Broad exploration (an unfamiliar module, a long sequence of lookups, wide research) that you only need a short map of. One read-only explorer returns a brief handoff with `path:line` evidence; spot-check one claim instead of rereading everything. Long suites and builds on a large task, or a long session with heavy context, can also go to a worker so their output stays out of your context.
- **Parallelism.** Two or more genuinely independent units of behavior with disjoint files, each needing several minutes of work (several files or roughly 100+ changed lines), launched together in one turn. A unit is one piece of behavior with its code, tests and docs together; never split one behavior across a test writer, a docs writer and a code writer. A unit that depends on another is not independent.
- **A second pair of eyes** for a change that is hard to detect, undo or test (see Verification).

Keep it inline when the task is small or already understood, when the change is under about 100 lines (writing it costs less than briefing a worker), when you will read the files anyway before writing, or when the units need the same file. File count, a large task, or perceived risk alone do not justify a writer.

On a large task, note per task whether it ran inline or delegated, and why.

### Briefing a writer

One bounded writer per unit. The prompt is all the writer knows, so include:

- **Allowed edit surfaces.** Put exact repository-relative paths or narrow globs, one per line, under an `## Allowed edit surfaces` heading, plus any pre-existing untracked files it may write and the directories where new files are allowed. Never use `.`, a bare repository root or an absolute path; wrap a path with whitespace in backticks. The section ends at the next Markdown heading, so put prose after it. Keep it as narrow as the task: its purpose is that the writer cannot damage unrelated work and you can check its diff against a known list.
- **Where it needs more.** A writer that needs a path beyond its surface reports the exact candidate paths with reasons and waits; it does not widen the surface itself. You add a path yourself when it serves the already authorized objective in the same repository and you have checked ownership, existing work and overlap with other writers. A new objective or product scope, an unapproved repository, private material, a destructive action or missing consent goes to the human, with the derived candidate paths as a closed choice under the blocking-prompt rules in the `rdd-review` skill. A continuation replaces the inherited section, so carry every path still needed.
- **Spec by reference** and the acceptance criteria (see the protocol in `SKILL.md`), the applicable test runner and test-first policy, and the exact verification commands.
- **Existing helpers and invariants.** Name the existing function that creates or changes shared state (for example the one that adds an entry other commands also add) and the invariants it keeps (ordering, uniqueness, validation, normalization). Units built in parallel cannot see each other, so the prompt is the only place they learn this; whoever writes reuses that function rather than re-implementing the step with a different shape.
- **Git.** Writers do not commit, push or run repository-wide formatters, generators or installs; you own git, because commit boundaries are your reviewable slices.

Parallel units in one repository share the working tree only with disjoint surfaces; a shared file has one owner, or you edit it at the end. Check each writer's diff against its surface before accepting it, then run one seam check (the full suite, once). Units that need the same file use isolated worktrees, and work in another repository goes in a fresh worktree based on that repository's main.

Tell a writer to keep scratch state in a `mktemp -d` directory outside the worktree and to report its paths; you clean up.

### Verification

Run the change's own focused test and suite first; for a delegated change the writer runs the commands you list under `## Verification` in the foreground and reports `<command>: <observed result>`. Name any `## Known environmental failures` (exact test names or command lines already failing on the base) so the writer reports them as evidence instead of treating them as its own failures; any other failing required command makes the writer return `partial`. Re-run one reported command yourself before delivery.

An independent verifier is worth its cost only when a mistake would be hard to detect, hard to undo or reach beyond the change, which is the high-risk list in `SKILL.md`. Name the item and run `gentle-claude review assess --cwd <repo> --agent <runtime-agent-id> --json --escalate-item <1-6> --escalate-reason "<one line>"` over the diff. The assessment `risk` (`passive`, `medium`, `high`) informs the choice: passive needs a structural readback, medium relies on the writer's own verification, and a verifier is for a named high-risk item. Size, a native tier on its own, a failed assessment, or the model that wrote the change are not reasons. When several inline deliveries make up one feature, one verifier at the end beats one per delivery, unless a delivery itself names a high-risk item.

- **Handoff.** Give the verifier the whole feature document (every `S#`, not one task), the baseline commit and the probe command forms; name the kind of change and reference `_shared/verify-method.md` in the installed skills directory. The verifier is read-only and returns a verdict per `S#` plus probes; hand the probes to the writer to add as regression tests.
- **Corrections.** Send every reported blocker back in one correction batch, then recheck only those blockers. A second correction is for a blocker still failing; a new finding is not a reason for another round. Blockers still open leave the unit `partial` with the genuine human decision named; independent work continues.
- **RDD on.** Native review is an extra outside view that runs after the verifier and never replaces it. Read the switch with `gentle-claude review mode status` (read-only; treat a failure as `unknown`). A declined consent or disabled clone changes nothing about verification. Lifecycle rules are in the `rdd-review` skill.

### Workers

The installed `gentle-ai-explore`, `gentle-ai-worker` and `gentle-ai-verify` agents already carry their model and effort (`odd-explorer`, `odd-worker`, `odd-verify`). When one is unavailable, use a general agent and pass the model and effort from that role's assignment; omit `effort` when the Agent tool lacks it (Claude Code 2.1.292+) or the value is `default`.

After a tooling or worktree incident: stop writing, capture `git status`, diagnose with no edits, then apply only confirmed recovery steps. Delivery strategy is in `odd-reference.md`.
