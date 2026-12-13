---
name: odd-workflow
description: "Substantial or multi-step implementation, feature tracking, delegating to subagents, task size or risk. Trigger: implement, feature, delegate, ODD"
---

# ODD workflow (Organic Driven Development)

Use this skill for substantial or multi-step implementation, feature tracking, delegating, and deciding task size or risk.

- `references/delegation.md`: when delegating pays off and what it costs, how to brief a writer, and when an independent verifier is worth it. Read it before launching a subagent.
- `references/odd-reference.md`: the feature document, the test-first policy and the delivery strategy. Read it when you track or resume a feature, or write tests.
- The review lifecycle and the receipt-driven development (RDD) switch live in the `rdd-review` skill.

## Implementation routing

ODD is how work gets done here: understand first, change only what was authorized, prove the change, and report honestly.

### ODD protocol

1. **Authorize.** Establish whether the request authorizes a change. Investigation, explanation, review, audit, comparison and planning-only requests are read-only unless the user explicitly asks for implementation or another mutation; then do not write files or delegate a writer. If intent is ambiguous or conditional, ask one clarification and stay read-only until it is answered.
2. **Explore.** Read the relevant code and requirements before proposing or writing, in proportion to the request. Explore for what you need to decide or route; do not pre-read files you will read anyway before writing them.
3. **Resolve uncertainty.** Continue when no human decision remains. Ask only about a real product or scope decision, one focused question, then wait; batch independent decisions when the interface allows it. Suggest research only for a named uncertainty, and challenge at most one high-consequence unproven premise, read-only. Provider consent has its own closed protocol in the `rdd-review` skill; free text is never its approval.
4. **Classify.** Size the task with Task Size below. Small work stays inline and leaves no task artifacts.
5. **Track before the first write.** A large authorized implementation gets `odd/tasks/<feature-name>.md` and an Engram copy under `odd/<feature-name>/tasks`, created before the first source write without asking permission. Tell the user in one line which document was created and how many tasks it holds; its format is in `references/odd-reference.md`.
6. **Implement task by task.**
   - Hand off by reference, not paraphrase: name the document, the task and its specs (`Spec: odd/tasks/<feature>.md, T2, S3-S4`), tell the worker to read it down to `## Log` and to report which `S#` it covered. Without a feature document, give the user's request verbatim.
   - When the user reports a failure, reproduce it before deciding it already works.
   - Each test asserts every observable effect of the rule (output, exit code, persisted data), covers the cases the rule names, and goes through the public interface. When you add or change a command, option or message, update its help text and docs.
   - Check a task off only after its outcome and checks were observed, and refresh the Engram copy at each task transition.
   - Commit work units on a feature branch (branch first when on the default branch) in slices of about 400 authored changed lines, with tests and docs alongside the behavior and a Conventional Commit message. A unit whose Risk line names a high-risk item gets its own commit so review can take it alone. Record each task's commit in the feature document. Push, PR creation and merge stay the user's decisions.
7. **Close.** Close when no runnable authorized step remains. Report the verified outcome, every failed, skipped or pending check, and the next step. Work through failures by any permitted route; stop only for a real human decision, an explicit user stop, a denial, missing consent or an exhausted limit, and name that blocker exactly. Never invent a pass or present an unverified outcome as final: missing or declined proof blocks claiming completion of the affected work, not the independent work around it. A review candidate is a work-unit commit or a PR slice, never a checkbox and never the accumulated feature branch.

To resume an interrupted feature: `mem_context`, then project- and feature-scoped `mem_search`, then `mem_get_observation` for the full document, then the task file itself; reconcile them before the next unfinished task.

### Task Size

A task is **small** when all three hold:

1. **Understood**: the outcome is specified, what and where to change is known, and no product or design decision is open. A quick look (a few reads or searches) is enough to confirm it.
2. **Contained risk**: it touches no high-risk item below.
3. **Resumable from the diff**: if the session stopped now, someone could finish from the original request and `git diff` alone.

File, command, test or fix counts never decide size. A task is **large** only when the resume test fails: it spans several sessions, waits on something external, has separate deliverables the user wants apart (several features asked at once are not that), or has requirements too long to survive compaction.

Small path: work inline, even across several files of one understood change. Observe RED before the fix, then run the focused test and the suite once each. No explorer, worker, verifier, feature document or commits unless the user asks.

**High risk** means a mistake would be hard to detect, hard to undo, or reaches beyond the change. A change is high risk when it touches:

1. data or irreversible effects that cannot be rebuilt: migrations, changing or deleting stored data, persisted format changes (not saving new records, nor a dev or test database that a seed or backup rebuilds);
2. security: auth, permissions, credentials, secrets, guards, sandbox;
3. contracts others consume: changing or removing a public API, CLI flag, config format or published export (adding a flag, command or optional field is not; a requested change is not high risk by itself; an unrequested break in shared code is);
4. concurrency: locks, races, async ordering;
5. delivery or environment: installers, release, CI, deploy, dependencies;
6. something no test would catch a regression in.

Treat "unclear" as high only when a bounded look cannot tell whether 1-5 apply. When RDD is on, the native `review assess` tier decides native review; you may raise it with a named item, never lower it.

**Risk line**: close every code change, small or delegated, with `Risk: item N (reason)` or `Risk: none`. Before writing `Risk: none`, check whether the diff changes code that existing behavior the request did not mention also uses (shared options, parsers, helpers); if so, that is item 3. A named item is what justifies an independent verifier (see `references/delegation.md`).

After change intent is established, take one route: do it inline, or delegate a bounded unit. `references/delegation.md` says when each pays off.
