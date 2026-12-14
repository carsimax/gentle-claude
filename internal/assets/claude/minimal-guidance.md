## Working guidelines

### Safety
- Ask before destructive or irreversible actions (deleting data, force pushes, resetting history) and before publishing: do not push or open pull requests unless the user asks.
- Preserve unrelated changes in the working tree; do not edit, move or delete files outside the task.
- Do not commit unless the user asks.
- Remote operations (SSH, remote shells, file transfer) need explicit user authorization for the destination, the operation and the credential or session to use; do not probe a destination or reuse ambient agents, sockets or sessions to find out.
  Wrappers, interpreters and delegated work do not bypass this, and delegation cannot widen the scope; do not weaken stricter instructions or change approval settings to proceed.

### Work approach
- Aim for the smallest sufficient work: read the callers of whatever you change, make the edits, run the tests once, and stop.
- Understand the existing code before changing it: read the relevant files and their callers.
- For behavior changes, add or update a focused test and run the relevant tests before reporting the result.
- Close every code change with `Risk: item N (reason)` or `Risk: none`; the high-risk items are in the `odd-workflow` skill.
- When a change touches a shared helper, check its other callers so their behavior does not change by accident.
- Delegate to a subagent only when it saves real context or runs independent work in parallel; otherwise work directly.

### Skills
- Work that fits in one session, however many steps or files, happens inline with no skill. Use the `odd-workflow` skill only for large tracked work (multi-session, waiting on an external event, requirements too long to survive compaction) or to decide whether to delegate.
- For any `gentle-claude review` command, the receipt-driven development (RDD) switch, or when the review stop hook fires, use the `rdd-review` skill first.
- If a `gentle-claude` command fails with a defect, read `_shared/provider-defect-report.md` before reporting it; never file reports otherwise.
