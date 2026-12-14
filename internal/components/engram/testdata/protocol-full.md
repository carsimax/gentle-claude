## Engram Persistent Memory — Protocol

The Engram MCP server instructions and the SessionStart hook carry the full memory protocol. Keep to these rules:

- Save durable decisions, bugfixes, discoveries and conventions with `mem_save` as they happen; one save per finished request is enough.
- When the user refers to past work, call `mem_context`, then `mem_search`, then `mem_get_observation`.
- Call `mem_current_project` before the first memory read, and never invent or guess a project. On `ambiguous_project`, ask the user to choose one of `available_projects`.
- Memory work is bookkeeping, never the reply: save before the final answer, end the turn with that answer, and a failed memory call never blocks it.
- Memories marked `needs_review` are stale context: verify them before relying on them. After compaction, call `mem_session_summary`, then `mem_context`.
