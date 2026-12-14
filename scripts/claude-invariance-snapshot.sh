#!/usr/bin/env bash
# Claude invariance snapshot (claude-only-fork, spec S2).
#
# Builds gentle-claude from this worktree, installs + syncs agent claude-code into
# a throwaway fake HOME and prints a manifest of every rendered file:
#   <sha256>  <mode>  <path relative to fake HOME>
#   link  <target>  <path>             (symlinks)
# Every cut step must reproduce the committed baseline byte for byte:
#   scripts/claude-invariance-snapshot.sh --check odd/evidence/claude-invariance-baseline.txt
#
# Usage: claude-invariance-snapshot.sh [--keep] [--check <baseline-file>]
#
# ISOLATION (by construction): HOME, GENTLE_AI_HOME and XDG_* are all set to
# paths inside a fresh mktemp -d directory, and every gentle-claude invocation
# runs through `env -i`, so nothing from the caller's environment (real HOME,
# CLAUDE_CODE*, CLAUDECODE, GENTLE_AI_* ...) reaches the binary. The only
# thing inherited is a PATH, plus a stub engram placed first in it. The real
# ~/.claude and ~/.gentle-ai are never named by this script.
#
# CONFIGURATION ORIGIN: the flags below mirror the maintainer's real
# ~/.gentle-ai/state.json (read-only inspection, 2026-12-10): components
# engram,skills,context7,permissions,claude-theme,persona; persona neutral; preset full-gentleman;
# claude_permission_mode chuck-norris. (The retired --orchestrator-mode
# full-delegation flag is no longer passed: organic is the only workflow.) rdd_mode and
# community_tools (codegraph) are not seeded: codegraph needs the network and
# its npm/MCP effects are not gentle-ai rendered files; rdd_mode is state
# only. Nothing is copied from the real state file.
#
# NETWORK: GENTLE_AI_ENGRAM_BIN points at a stub engram so no download, brew
# or go install happens.
#
# MANIFEST EXCLUSIONS (decided empirically from repeated runs; see EXCLUDES):
#   see the find expression below, each entry has its reason inline.
set -euo pipefail

KEEP=0
CHECK=""
while [ $# -gt 0 ]; do
  case "$1" in
    --keep) KEEP=1 ;;
    --check) shift; CHECK="${1:?--check needs a baseline file}" ;;
    -h|--help) sed -n '2,12p' "$0"; exit 0 ;;
    *) echo "unknown argument: $1" >&2; exit 2 ;;
  esac
  shift
done

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
if [ -n "$CHECK" ]; then
  case "$CHECK" in /*) ;; *) CHECK="$PWD/$CHECK" ;; esac
  [ -f "$CHECK" ] || { echo "baseline not found: $CHECK" >&2; exit 2; }
fi

# pwd -P: the store opens paths without following symlinks, and macOS /var is one.
TMP="$(cd "$(mktemp -d)" && pwd -P)"
cleanup() {
  if [ "$KEEP" = 1 ]; then echo "kept: $TMP" >&2; else rm -rf "$TMP"; fi
}
trap cleanup EXIT

BIN="$TMP/bin"
FAKE="$TMP/home"
mkdir -p "$BIN" "$FAKE/.xdg/config" "$FAKE/.xdg/state" "$FAKE/.xdg/cache"

(cd "$ROOT" && go build -o "$BIN/gentle-claude" ./cmd/gentle-claude) >&2

printf '#!/bin/sh\necho "engram 1.0.0"\n' > "$BIN/engram"
chmod +x "$BIN/engram"

run() {
  env -i \
    HOME="$FAKE" \
    GENTLE_AI_HOME="$FAKE/.gentle-ai" \
    XDG_CONFIG_HOME="$FAKE/.xdg/config" \
    XDG_STATE_HOME="$FAKE/.xdg/state" \
    XDG_CACHE_HOME="$FAKE/.xdg/cache" \
    TMPDIR="$TMP" \
    GENTLE_AI_ENGRAM_BIN="$BIN/engram" \
    PATH="$BIN:/usr/bin:/bin:/usr/sbin:/sbin" \
    LANG=C.UTF-8 \
    "$BIN/gentle-claude" "$@"
}

# SEEDED STATE (minimum), copied from the maintainer's real state.json (read-only, 2026-12-10):
#   claude_phase_assignments   no CLI flag; drives the model:/effort: lines of the rendered agents
#   community_tools, community_tools_configured   install has no flag for it; sync only renders the
#                              CodeGraph guidance and tool grants when state selects codegraph
# Every other state field is produced by install/sync themselves.
mkdir -p "$FAKE/.gentle-ai"
cat > "$FAKE/.gentle-ai/state.json" <<'JSON'
{"community_tools":["codegraph"],"community_tools_configured":true,"claude_phase_assignments":{"default":{"effort":"medium","model":"sonnet"},"jd-fix-agent":{"effort":"medium","model":"sonnet"},"jd-judge-a":{"effort":"medium","model":"opus"},"jd-judge-b":{"effort":"medium","model":"sonnet"},"odd-explorer":{"effort":"medium","model":"sonnet"},"odd-verify":{"effort":"medium","model":"opus"},"odd-worker":{"effort":"medium","model":"sonnet"},"orchestrator":{"model":"opus"},"readability":{"effort":"medium","model":"sonnet"},"refuter":{"effort":"medium","model":"opus"},"reliability":{"effort":"medium","model":"sonnet"},"resilience":{"effort":"medium","model":"sonnet"},"risk":{"effort":"medium","model":"opus"},"validator":{"effort":"medium","model":"opus"}}}
JSON

# CODEGRAPH (no network): a stub `codegraph` on the controlled PATH reports the real version (1.6.7,
# needs >= 1.4.1) and `install` is a no-op. The third-party `codegraph install` normally writes the
# MCP entry below into ~/.claude.json, so it is SEEDED here verbatim from the real ~/.claude.json.
# gentle-ai then detects CLI + wiring and renders the guidance block and the codegraph tool grants.
# Not covered (written by upstream codegraph, not gentle-ai): its prompt-hook and mcp__codegraph__*
# permission in settings.json.
printf '#!/bin/sh\ncase "$1" in --version) echo "CodeGraph v1.6.7" ;; esac\nexit 0\n' > "$BIN/codegraph"
chmod +x "$BIN/codegraph"
cat > "$FAKE/.claude.json" <<'JSON'
{"mcpServers":{"codegraph":{"alwaysLoad":true,"args":["serve","--mcp"],"command":"codegraph","type":"stdio"}}}
JSON
chmod 600 "$FAKE/.claude.json"

run install --agent claude-code \
  --components engram,skills,context7,permissions,claude-theme,persona \
  --persona neutral --preset full-gentleman \
  --permission-mode chuck-norris >&2
run sync --agent claude-code >&2

# Exclusions (paths relative to the fake HOME):
#   .gentle-ai/state.json     timestamps (last_update_check, last_synced_at, rdd_mode_recorded_at) and the installed binary version
#   .gentle-ai/backups        backup snapshots, named by timestamp
#   .gentle-ai/telemetry*     telemetry ids/queues
#   .gentle-ai/*.lock, *.log  locks and logs
#   .xdg, Library             XDG dirs and macOS caches created by tools (device ids, Homebrew cache)
#   Normalisation (not an exclusion): the random $TMP prefix is rewritten to <TMP> before hashing,
#   because .claude.json records the stub engram path ($TMP/bin/engram) as the engram MCP command.
cd "$FAKE"
# sha256 of stdin: sha256sum on GNU systems, shasum on macOS/BSD.
sha256() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum; else shasum -a 256; fi
}
manifest() {
  find . \( -path ./.xdg -o -path ./Library -o -path ./.gentle-ai/backups \) -prune -o \
    \( -type f -o -type l \) \
    ! -name '*.lock' ! -name '*.log' ! -path './.gentle-ai/state.json' ! -path './.gentle-ai/telemetry*' \
    -print | LC_ALL=C sort | while IFS= read -r p; do
      rel="${p#./}"
      if [ -L "$p" ]; then
        printf 'link  %s  %s\n' "$(readlink "$p")" "$rel"
      else
        # GNU stat first: there `-f` is "filesystem status" and succeeds with unrelated output.
        mode="$(stat -c '%a' "$p" 2>/dev/null || stat -f '%Lp' "$p")"
        if grep -qF "$TMP" "$p"; then
          sum="$(LC_ALL=C sed "s#$TMP#<TMP>#g" "$p" | sha256 | cut -d' ' -f1)"
        else
          sum="$(sha256 < "$p" | cut -d' ' -f1)"   # plain sha256 of the file
        fi
        printf '%s  %s  %s\n' "$sum" "$mode" "$rel"
      fi
    done
}

OUT="$TMP/manifest.txt"
manifest > "$OUT"

if [ -n "$CHECK" ]; then
  if diff -u "$CHECK" "$OUT"; then
    echo "invariance OK: $(wc -l < "$OUT" | tr -d ' ') entries identical" >&2
  else
    echo "invariance FAILED: manifest differs from $CHECK" >&2
    exit 1
  fi
else
  cat "$OUT"
fi
