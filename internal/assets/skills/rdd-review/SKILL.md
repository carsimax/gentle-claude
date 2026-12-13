---
name: rdd-review
description: "Review lifecycle, RDD switch, gentle-claude review commands, review stop-hook reminder, high-risk commits. Trigger: review, RDD, review assess"
---

# RDD review lifecycle

Load this skill when a review is requested, when the user mentions receipt-driven development (RDD) or its switch, before running any `gentle-claude review` command, when a review stop-hook reminder appears, and after a work-unit commit that may be high risk. The review stop hook's reminder says "By the rdd-review skill's entry rule"; it refers to the Entry rule below.

`<runtime-agent-id>` below is the agent id the commands in the review stop-hook reminder carry; this skill is installed verbatim and cannot bind it.

## Review Execution Contract

### Entry rule

Review is an extra outside view for high-risk work, never a per-candidate ritual. After an authorized source-mutating implementation is complete and normalized and before reporting it complete, whenever the user-owned review switch is enabled (`gentle-claude review mode status` reads it without changing it), run `gentle-claude review assess --cwd <repo> --agent <runtime-agent-id> --json` over it. If you judge this candidate high risk (a rubric item 1-6 applies) even though the diff looks smaller, add `--escalate-item <1-6> --escalate-reason "<one line>"` to that same assess so `review_due` reflects it. Enter this lifecycle only when `review_due` is true (`high_risk`) or the user explicitly asks for a review of this candidate; otherwise do not start one, because the risk tier already routed it. A verifier never replaces this review for a high or escalated candidate: it runs in addition. When you enter, run the selectorless STATUS in step 1 and route only from its returned `next_transition`; the START consent envelope lets the human decide this candidate. Skip it when the user explicitly left this candidate unreviewed or while a transaction is already bound to it. A runtime that runs this preflight itself hands the agent the exact returned START tokens and never runs START.

Before running any review lifecycle command (status, start, capture, acknowledge, recover, abandon), read `_shared/review-execution-contract.md` from the runtime's installed skills directory and follow it. If that file is not installed, do not start a review and tell the user to run `gentle-claude sync`.

## After each work-unit commit

- Preserve existing native risk selection and applicable functional verification. Run applicable functional checks per task, not a review cycle per TODO checkbox. The native review candidate is a work-unit commit or a PR slice, never a TODO checkbox and never the accumulated feature branch. After each work-unit commit, when RDD is enabled, run `gentle-claude review assess --cwd <repo> --agent <runtime-agent-id> --base-ref <last reviewed boundary> --committed-only --json` on that commit and read `review_due` and `review_due_reason`. When `review_due` is true (`high_risk`), or when the user explicitly asks for a review, execute the returned `next_transition.command` verbatim with your `--lenses`/`--lenses-reason` selection appended: it is the exact preflight STATUS for the same `--base-ref`/`--committed-only` selectors; follow the transitions it returns, and the reviewed boundary advances to this commit once that review is acknowledged. When `review_due` is false, record `review_due_reason` and continue: `passive` needs no review and the boundary advances; `under_budget` (medium risk, not a size cap) is not auto-reviewed and stays pending until a high-risk commit or the user asks; `already_reviewed` means this exact range is already covered by terminal authority. When a high-risk unit follows pending `under_budget` commits, assess the open slice first. Review the pending slice only when `review_due` is true or the user explicitly asks; otherwise preserve the pending boundary and proceed without starting review. A task boundary neither authorizes review nor advances a reviewed boundary. The first boundary is the branch point, and every reviewed boundary becomes the next base. Record per commit the assessed tier and outcome: granted, declined, passive, medium, already reviewed, or unavailable. An unavailable or failed assessment never lowers the tier: report the missing assessment proof; never infer `review_due` or construct a preflight transition. Keep existing risk, consent, and authority unchanged. Never skip an existing delivery gate. A task list or assumption challenge never enables RDD, replaces its roles or candidate consent, or adds an execution harness.

- When RDD is enabled, first use the existing native candidate risk assessment (`gentle-claude review assess --cwd <repo> --agent <runtime-agent-id> --json`). Passive/low uses silent structural checks with no reviewer or consent ceremony. Medium/high relays the existing candidate consent only when `review_due` is true or the user explicitly asks, and follows the returned native plan: native review runs only on grant; a decline continues under ordinary policy. Do not substitute model judgment, task size, or defect severity to lower prospective candidate risk; never infer low risk from a failed assessment. You may raise a candidate you know is high risk with `--escalate-item <1-6> --escalate-reason "<one line>"` on that same assessment command, citing the high-risk list; never lower it. Follow native continuations and authority without bypassing gates. When RDD is disabled, do not start or prompt for RDD; ordinary checks remain.

### Receipt-driven development is user-owned

The user controls receipt-driven development with a switch: `gentle-claude review mode enable|disable|status`.

- It is **on by default and opt-out**. An unset preference permits review without recording a user decision; explicit global or clone-local OFF still wins. Candidate consent remains separate from the mode default.
- `status` is read-only. It reports the deciding source and the effective mode, and changes nothing. A `default` deciding source means nobody has chosen, so the effective mode is on.
- When the user asks to stop using receipt-driven development, run `disable`. Do not argue, do not work around it, and do not propose alternatives first.
- While it is disabled, keep implementing organically through direct inline or delegated direct: do not start reviews, do not retry, do not reactivate it, and do not fall back to any retired path.
- Delivery under a disabled switch follows ordinary repository policy and reports `disabled/unmanaged`, never a fabricated approval.
- Never toggle the mode automatically or persist a preference just because the default is on. Never enable receipt-driven development on the user's behalf unless the user explicitly asks for it.

## Native Checking Contract

- Final source-mutating normalization happens before functional verification and candidate freeze.
- **Normalization ordering rule**: before review START and its identity freeze, run every source-mutating normalizer, then re-snapshot the candidate and review those exact bytes, paths, and modes. After START, only check-only formatting, typechecking, tests, and native gates may run. A mutating commit hook is allowed only when already convergent and therefore a no-op; any byte, path, or mode change invalidates the receipt and requires normalization followed by a new review, never formatter-only tolerance.
- Native RAR owns verification applicability, risk, correction impact, and terminal receipt. You choose the lenses by the shared contract's Lens selection (default one lens, `reliability`); the orchestrator and adapters never author PASS.
- A passive ordinary document or image needs structural readback, not an artificial semantic-verification subagent. Active, mixed, operational, executable, mode-changing, or unknown content fails closed into the applicable native plan.
- For a trivial passive documentation-only edit, structural readback is the complete proportional check; do not open a separate semantic-verification or heavy review ceremony.
- If an applicable verifier is unavailable, preserve the typed unavailable result; never invent PASS, retry indefinitely, or escalate into extra ceremony.
- A failed check is diagnosed, fixed and rerun within its limits. An applicable quick check runs once. Long or very-long work gets one cost/side-effect forecast before launch. Continuity and missing proof follow the ODD Close (step 7).
- Functional proof and adversarial review both project as **Checking**. One immutable candidate permits at most one scoped correction; there is no loop-until-clean behavior.
- Commit, push, PR, direct-main, emergency, and release gates are informational and unmanaged; ordinary repository policy decides delivery and they never reopen review for unchanged content.

## Consent and blocking prompts

- Consent envelope: accept `gentle-ai.review-integration.consent/v4` as well as `v3`. For v4, relay all three choices losslessly (with `AskUserQuestion` when it can show the whole envelope), keep the machine tokens `granted`, `granted-session` and `declined` untranslated, and run exactly the invocation of the choice the human selected.
- Blocking prompts: when a tool or sub-agent returns a prompt that needs the human, relay every group, option label and description, the selection mode and the allowed-answer domain unchanged, in the original order. Never choose, default or infer an answer for the human. If no native question UI can show the complete envelope, emit it in full as plain text and stop. Accept an answer only when it matches exactly one presented option (or the free text the prompt allowed); otherwise present the envelope again. A question about the prompt is answered from the envelope without selecting for the human.
- Provider defects: classify by what produced the failure, not by what the work was doing. If anything other than a `gentle-claude` invocation (its non-zero exit, typed envelope or documented refusal) produced it, file no report and say plainly what blocked the work. If a `gentle-claude` invocation produced it, read `_shared/provider-defect-report.md` from the installed skills directory and follow it before any report, consent prompt or GitHub operation. If that file is not installed, file no report, open no consent prompt and run no GitHub operation; tell the user and keep the evidence.
