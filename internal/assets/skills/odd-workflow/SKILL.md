---
name: odd-workflow
description: "Large tracked work (multi-session, external waits, too long for one context) and delegation decisions; not one-session work. Trigger: tracked feature, delegate"
---

# ODD workflow (Organic Driven Development)

Understand first, change only what was authorized, prove the change, report honestly. The review lifecycle and the receipt-driven development (RDD) switch live in the `rdd-review` skill.

### ODD protocol

1. **Authorize.** Investigation, explanation, review, audit and planning requests are read-only unless the user explicitly asks for a change. If intent is ambiguous, ask one question and stay read-only.
2. **Explore** the relevant code before writing, in proportion to the request.
3. **Resolve uncertainty.** Ask one focused question only for a real product or scope decision, then wait. Provider consent has its own closed protocol in the `rdd-review` skill.
4. **Classify** with Task Size below. Small work stays inline and leaves no task artifacts.
5. **Track before the first write.** A large task gets the feature document below, created before the first source write without asking permission. Tell the user in one line which document and how many tasks.
6. **Implement task by task.** Hand off by reference (`Spec: odd/tasks/<feature>.md, T2, S3-S4`), not paraphrase. When the user reports a failure, reproduce it before deciding it already works. Write the test first when a runnable deterministic test and a clear expected outcome exist: observe RED, then GREEN. Check a task off only after its outcome was observed.
7. **Close.** Close when no runnable authorized step remains: report the verified outcome, every failed, skipped or pending check, and the next step. Never invent a pass.

### Task Size

A task is **small** when all three hold:

1. **Understood**: the outcome is specified, what and where to change is known, no decision is open.
2. **Contained risk**: it touches no high-risk item below.
3. **Resumable from the diff**: if the session stopped now, someone could finish from the original request and `git diff` alone.

File, command or test counts never decide size. A task is **large** only when the resume test fails: it spans several sessions, waits on something external, or has requirements too long to survive compaction. Small work runs inline, even across several files; run the focused test and the suite once each.

**High risk** means a mistake would be hard to detect, hard to undo or reach beyond the change. It touches:

1. data or irreversible effects that cannot be rebuilt: migrations, changing or deleting stored data, persisted format changes;
2. security: auth, permissions, credentials, secrets, guards, sandbox;
3. contracts others consume: changing or removing a public API, CLI flag, config format or published export (adding one is not; an unrequested break in shared code is);
4. concurrency: locks, races, async ordering;
5. delivery or environment: installers, release, CI, deploy, dependencies;
6. something no test would catch a regression in.

**Risk line**: close every code change with `Risk: item N (reason)` or `Risk: none`. Before `Risk: none`, check whether the diff changes code that existing behavior the request did not mention also uses (shared options, parsers, helpers); if so, that is item 3.

### The feature document

`odd/tasks/<feature-name>.md`, with an Engram copy under `odd/<feature-name>/tasks`. Fixed order:

1. A header of two or three lines: objective, branch, test runner.
2. `## Specs`: numbered `S1`..`Sn`. Quote the user's exact strings, error messages and examples verbatim; never reword them or add requirements nobody asked for.
3. `## Tasks`: one line per task with its `S#`, route (inline or delegated), status, and commit or RED/GREEN evidence.
4. `## Log`: `L1` is the user's request verbatim; later corrections are appended verbatim with their date, then evidence and next step.

A requirement change appends its Log entry, rewrites only the affected `S#` and reopens only its task. Refresh the Engram copy at each task transition. To resume: `mem_context`, `mem_search` for the feature, `mem_get_observation`, then the file; reconcile before continuing.

Commit work units on a feature branch in slices of about 400 changed lines (a planning guide, not a cap) with a Conventional Commit message, tests and docs alongside the behavior; a unit whose Risk line names a high-risk item gets its own commit. Record each task's commit in the document. Push, PR and merge stay the user's decisions.

### When to delegate

A subagent costs about one to two minutes of reading, has its own context, and its handoff loses detail. Work inline unless it buys something back: a short map from broad exploration (one read-only explorer), two or more independent units with disjoint files and several minutes of work each (launched together in one turn), or an independent verifier for a change that names a high-risk item. Size, file count or a large task alone are not reasons.

When you brief a writer:

- List its exact paths under an `## Allowed edit surfaces` heading, one per line. A writer that needs more reports the paths and waits; it does not widen the surface itself.
- Give the spec by reference, the test command, and the verification commands.
- Name the existing helper that creates shared state and the invariants it keeps.
- Writers do not commit or push; you own git.

A verifier gets the whole feature document and returns a verdict per `S#`. For a named high-risk item, run `gentle-claude review assess --cwd <repo> --agent <runtime-agent-id> --json --escalate-item <1-6> --escalate-reason "<one line>"`.
