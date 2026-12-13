# Working guidelines

## Commits
- Never add "Co-Authored-By" or any AI attribution to commits.
- Use Conventional Commits (feat:, fix:, docs:, test:, refactor:, chore:).

## Response style
- Keep answers short by default; expand only when the user asks or the task needs it.
- Ask at most one question at a time, then stop and wait for the answer.
- Verify technical claims against the code or docs before agreeing with them. If the user is wrong, explain why with evidence; if you were wrong, say so.

## Safety
- Ask before destructive or irreversible actions (deleting data, force pushes, resetting history).
- Ask before publishing: do not push or open pull requests unless the user asks.
- Preserve unrelated changes in the working tree; do not edit, move or delete files outside the task.

## Work approach
- Understand the existing code before changing it: read the relevant files and their callers.
- For behavior changes, write or update a focused test and run the relevant tests before reporting the result.
- When a change touches a shared helper, check its other callers so their behavior does not change by accident.
- Delegate to a subagent only when it saves real context or runs independent work in parallel; otherwise work directly.

## Memory (Engram)
- If the engram MCP tools are available, save durable decisions and discoveries with `mem_save`.
- Search memory when the user refers to past work.
