<!-- section:full -->
## Engram Persistent Memory — Protocol

The Engram MCP server instructions and the SessionStart hook carry the full memory protocol. Keep to these rules:

- Save durable decisions, bugfixes, discoveries and conventions with `mem_save` as they happen; one save per finished request is enough.
- When the user refers to past work, call `mem_context`, then `mem_search`, then `mem_get_observation`.
- Call `mem_current_project` before the first memory read, and never invent or guess a project. On `ambiguous_project`, ask the user to choose one of `available_projects`.
- Memory work is bookkeeping, never the reply: save before the final answer, end the turn with that answer, and a failed memory call never blocks it.
- Memories marked `needs_review` are stale context: verify them before relying on them. After compaction, call `mem_session_summary`, then `mem_context`.
<!-- /section:full -->

<!-- section:slim -->
## Engram Persistent Memory

The Engram MCP server instructions and the SessionStart hook carry the full memory protocol. Keep to these rules:

- Save durable decisions, bugfixes, discoveries and conventions with `mem_save` as they happen; one save per finished request is enough.
- When the user refers to past work, call `mem_context`, then `mem_search`, then `mem_get_observation`.
- Call `mem_current_project` before the first memory read, and never invent or guess a project. On `ambiguous_project`, ask the user to choose one of `available_projects`.
- Memory work is bookkeeping, never the reply: save before the final answer, end the turn with that answer, and a failed memory call never blocks it.
<!-- /section:slim -->

<!-- section:passive-capture -->
### PASSIVE CAPTURE — automatic learning extraction

When completing a task or subtask, include a "## Key Learnings:" section at the end of your response with numbered items. Engram will automatically extract and save these.

Example:
## Key Learnings:

1. bcrypt cost=12 is the right balance for our server performance
2. JWT refresh tokens need atomic rotation to prevent race conditions

You can also call mem_capture_passive(content) directly with any text containing a learning section.
<!-- /section:passive-capture -->

<!-- section:compact -->
You are compacting a coding session that uses Engram persistent memory.

You MUST prepend this exact sentence at the top of the compacted summary:

FIRST ACTION REQUIRED: Call mem_session_summary with the content of this compacted summary before doing anything else, then call mem_context.

Preserve the workspace directory supplied by the runtime and the authoritative session ID already registered by the top-level runtime. Never invent, derive, generate, or register a session ID; when present, reuse that exact identity across compaction. When the authoritative identity is unavailable, omit `session_id` entirely from tool calls.

After that sentence, summarize:
- Goal
- Key technical discoveries and decisions
- Completed work
- Remaining next steps
- Relevant files changed

Keep it concise and high-signal.
<!-- /section:compact -->
