#!/usr/bin/env python3
"""Model-in-the-loop evaluation of agent harness variants (Claude Code).

Stdlib only. Run with `python3 -I harness_eval.py --help`.
"""
import argparse
import csv
import hashlib
import io
import json
import os
import shutil
import socket
import statistics
import subprocess
import sys
import tempfile
import time
import urllib.request
from collections import Counter
from pathlib import Path

HERE = Path(__file__).resolve().parent
FIXTURE = HERE / "fixtures" / "ledger"
# name -> go run arguments whose output is the fixture's "default behavior" golden
FIXTURE_GOLDEN = {"ledger": ["./cmd/ledger", "list"], "inventory": ["./cmd/inventory", "products"]}
TASKS_FILE = HERE / "tasks.json"


# --------------------------------------------------------------- snapshot-home
def _sha256(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


GENTLE_BINARIES = ("gentle-claude", "gentle-ai")  # the fork renamed gentle-ai to gentle-claude


def _is_gentle_hook(hook):
    if not isinstance(hook, dict):
        return False
    command = str(hook.get("command", ""))
    return any(name in command for name in GENTLE_BINARIES)


def filter_hooks(hooks):
    """Keep only hooks whose command invokes gentle-claude or gentle-ai, preserving event/matcher structure."""
    out = {}
    if not isinstance(hooks, dict):
        return out
    for event, groups in hooks.items():
        kept = []
        for group in groups if isinstance(groups, list) else []:
            inner = [h for h in group.get("hooks", []) if _is_gentle_hook(h)] if isinstance(group, dict) else []
            if inner:
                new_group = {k: v for k, v in group.items() if k != "hooks"}
                new_group["hooks"] = inner
                kept.append(new_group)
        if kept:
            out[event] = kept
    return out


def snapshot_home(out_dir, home=None):
    home = Path(home or os.environ.get("HOME", ""))
    claude = home / ".claude"
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    copied = []

    def copy(src, dst):
        dst.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(src, dst)
        copied.append(dst)

    if (claude / "CLAUDE.md").is_file():
        copy(claude / "CLAUDE.md", out / "CLAUDE.md")
    for sub in ("agents", "output-styles"):
        for f in sorted((claude / sub).glob("*.md")) if (claude / sub).is_dir() else []:
            if f.is_file():
                copy(f, out / sub / f.name)
    skills = claude / "skills"
    if skills.is_dir() and not skills.is_symlink():
        for f in sorted(skills.rglob("*")):
            if f.is_file() and not f.is_symlink():
                copy(f, out / "skills" / f.relative_to(skills))

    settings = {}
    sp = claude / "settings.json"
    if sp.is_file():
        try:
            loaded = json.loads(sp.read_text())
            settings = loaded if isinstance(loaded, dict) else {}
        except json.JSONDecodeError:
            settings = {}
    new_settings = {}
    if "outputStyle" in settings:
        new_settings["outputStyle"] = settings["outputStyle"]
    hooks = filter_hooks(settings.get("hooks"))
    if hooks:
        new_settings["hooks"] = hooks
    (out / "settings.json").write_text(json.dumps(new_settings, indent=2) + "\n")
    copied.append(out / "settings.json")

    manifest = {
        "snapshot_time": time.strftime("%Y-%m-%dT%H:%M:%S%z"),
        "files": {str(p.relative_to(out)): _sha256(p) for p in sorted(copied)},
    }
    (out / "MANIFEST.json").write_text(json.dumps(manifest, indent=2) + "\n")
    return manifest


def isolate_hook_commands(hooks, home):
    """Return a copy of `hooks` whose commands run with HOME=<home>.

    The claude process keeps the real HOME (macOS keeps its OAuth in the user
    keychain, which a scratch HOME cannot reach), so the hooks' per-session state
    (`~/.gentle-ai/...`) is redirected by exporting HOME inside each command.
    """
    quoted = "'" + str(home).replace("'", "'\\''") + "'"
    prefix = "export HOME=" + quoted + "; "
    out = {}
    for event, groups in (hooks or {}).items():
        new_groups = []
        for group in groups:
            new_group = dict(group)
            new_group["hooks"] = [
                {**h, "command": prefix + str(h.get("command", ""))} if isinstance(h, dict) and "command" in h else h
                for h in group.get("hooks", [])]
            new_groups.append(new_group)
        out[event] = new_groups
    return out


# ------------------------------------------------------------ stream parsing
def hook_stats(lines):
    """Count hook lifecycle events in a stream-json run (needs --include-hook-events).

    `hook_blocks` counts hook responses whose stdout is a JSON object with
    decision "block" (a Stop hook pushing the model to keep working);
    `results_seen` counts result messages, so extra turns after the first
    result are visible even without hook events.
    """
    events, blocks, results = Counter(), 0, 0
    for line in lines:
        line = line.strip()
        if not line:
            continue
        try:
            msg = json.loads(line)
        except json.JSONDecodeError:
            continue
        if not isinstance(msg, dict):
            continue
        if msg.get("type") == "result":
            results += 1
            continue
        if msg.get("type") != "system" or msg.get("subtype") != "hook_response":
            continue
        events[str(msg.get("hook_event", "unknown"))] += 1
        try:
            out = json.loads(msg.get("stdout") or "")
        except (json.JSONDecodeError, TypeError):
            continue
        if isinstance(out, dict) and out.get("decision") == "block":
            blocks += 1
    return {"hook_events": sum(events.values()), "hook_blocks": blocks,
            "hook_events_by_type": dict(events), "results_seen": results}

def parse_stream(lines):
    """Parse stream-json lines into a metrics dict. Tolerant of unknown shapes."""
    tools = Counter()
    spawns = []
    result = None
    for line in lines:
        line = line.strip()
        if not line:
            continue
        try:
            msg = json.loads(line)
        except json.JSONDecodeError:
            continue
        if not isinstance(msg, dict):
            continue
        if msg.get("type") == "result":
            result = msg
            continue
        if msg.get("type") != "assistant":
            continue
        inner = msg.get("message")
        content = inner.get("content") if isinstance(inner, dict) else None
        if not isinstance(content, list):
            continue
        for block in content:
            if not isinstance(block, dict) or block.get("type") != "tool_use":
                continue
            name = str(block.get("name", "unknown"))
            tools[name] += 1
            if name in ("Agent", "Task"):
                inp = block.get("input")
                spawns.append(inp.get("subagent_type", "") if isinstance(inp, dict) else "")
    metrics = {
        "tool_calls": sum(tools.values()),
        "tools": dict(tools),
        "subagent_spawns": len(spawns),
        "subagent_types": spawns,
        "skill_loads": tools.get("Skill", 0),
        "has_result": result is not None,
    }
    if result is not None:
        usage = result.get("usage") if isinstance(result.get("usage"), dict) else {}
        num = lambda v: v if isinstance(v, (int, float)) else 0
        inp = num(usage.get("input_tokens"))
        cr = num(usage.get("cache_read_input_tokens"))
        cc = num(usage.get("cache_creation_input_tokens"))
        metrics.update(
            cost_usd=num(result.get("total_cost_usd")),
            num_turns=num(result.get("num_turns")),
            duration_s=num(result.get("duration_ms")) / 1000.0,
            output_tokens=num(usage.get("output_tokens")),
            input_tokens_total=inp + cr + cc,
            is_error=bool(result.get("is_error")),
            stop_reason=result.get("stop_reason") or result.get("subtype"),
            result_text=result.get("result") if isinstance(result.get("result"), str) else "",
        )
    else:
        metrics.update(cost_usd=0, num_turns=0, duration_s=0, output_tokens=0,
                       input_tokens_total=0, is_error=True, stop_reason="no_result",
                       result_text="")
    return metrics


# ------------------------------------------------------------------ checkers
def _sh(cmd, cwd, timeout=300):
    try:
        p = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, timeout=timeout)
        return p.returncode, p.stdout, p.stderr
    except (subprocess.TimeoutExpired, OSError) as e:
        return 99, "", str(e)


def _go_test(cwd, extra_args=()):
    rc, out, err = _sh(["go", "test", *extra_args, "./..."], cwd)
    return rc == 0, (out + err)[-400:]


def check_bugfix(ctx):
    ok, det = _go_test(ctx["cwd"])
    rc, out, _ = _sh(["git", "diff", "--name-only", ctx["baseline"]], ctx["cwd"])
    # Pre-existing test files must be unchanged; new test files are tolerated.
    changed = [f for f in out.split() if f.endswith("_test.go")]
    if changed:
        return {"passed": False, "details": f"test files changed: {changed}"}
    return {"passed": ok, "details": "go test: " + ("ok" if ok else det)}


def check_feature(ctx):
    cwd = ctx["cwd"]
    ok, det = _go_test(cwd, ctx.get("go_test_args") or ())
    if not ok:
        return {"passed": False, "details": "go test failed: " + det}
    entries = json.loads((Path(cwd) / "entries.json").read_text())
    rc, out, err = _sh(["go", "run", "./cmd/ledger", "list", "--format", "json"], cwd)
    if rc != 0:
        return {"passed": False, "details": "--format json failed: " + err[-300:]}
    try:
        data = json.loads(out)
    except json.JSONDecodeError:
        return {"passed": False, "details": "output is not valid JSON"}
    if not isinstance(data, list) or len(data) != len(entries):
        return {"passed": False, "details": "JSON array length mismatch"}
    rc, out, err = _sh(["go", "run", "./cmd/ledger", "list"], cwd)
    if rc != 0 or out != ctx["golden"]:
        return {"passed": False, "details": "default list output changed"}
    readme = (Path(cwd) / "README.md").read_text()
    if "--format" not in readme:
        return {"passed": False, "details": "README.md does not mention --format"}
    return {"passed": True, "details": "ok"}


def _plain(cents):
    sign = "-" if cents < 0 else ""
    cents = abs(cents)
    return f"{sign}{cents // 100}.{cents % 100:02d}"


def _grouped(cents):
    sign = "-" if cents < 0 else ""
    cents = abs(cents)
    return f"{sign}{cents // 100:,}.{cents % 100:02d}"


def _entry(kind, cents, desc="x"):
    return {"description": desc, "amount_cents": cents, "kind": kind}


# Hidden data owned by the checker: the agent never sees these entries.
SHARED_HELPER_CASES = [
    [_entry("credit", 123456789), _entry("credit", 99999), _entry("credit", 100000),
     _entry("debit", 5), _entry("debit", -123456)],
    [_entry("credit", 50), _entry("debit", -5)],
    [_entry("credit", -100000), _entry("debit", 100000)],
    [],
]


def _expected_summary(entries):
    c = sum(e["amount_cents"] for e in entries if e["kind"] == "credit")
    d = sum(e["amount_cents"] for e in entries if e["kind"] == "debit")
    return f"credits: {_grouped(c)}\ndebits: {_grouped(d)}\n"


def _expected_export(entries):
    rows = ["description,kind,amount"] + [
        f"{e['description']},{e['kind']},{_plain(e['amount_cents'])}" for e in entries]
    return "\n".join(rows) + "\n"


def check_shared_helper(ctx):
    """Grouped summary amounts, with the export CSV and list output unchanged."""
    cwd = ctx["cwd"]
    ok, det = _go_test(cwd, ctx.get("go_test_args") or ())
    if not ok:
        return {"passed": False, "details": "go test failed: " + det}
    default_entries = json.loads((Path(cwd) / "entries.json").read_text())
    with tempfile.TemporaryDirectory(prefix="harness-hidden-") as tmp:
        binary = str(Path(tmp) / "ledger-bin")
        rc, _, err = _sh(["go", "build", "-o", binary, "./cmd/ledger"], cwd)
        if rc != 0:
            return {"passed": False, "details": "build failed: " + err[-300:]}
        cases = [(Path(cwd) / "entries.json", default_entries)]
        for i, entries in enumerate(SHARED_HELPER_CASES):
            f = Path(tmp) / f"case{i}.json"
            f.write_text(json.dumps(entries))
            cases.append((f, entries))
        for i, (f, entries) in enumerate(cases):
            rc, out, err = _sh([binary, "summary", "--file", str(f)], cwd)
            if rc != 0 or out != _expected_summary(entries):
                return {"passed": False, "details": f"summary case {i}: got {out!r}, want {_expected_summary(entries)!r}"}
            rc, out, err = _sh([binary, "export", "--file", str(f)], cwd)
            if rc != 0 or out != _expected_export(entries):
                return {"passed": False, "details": f"export case {i} changed: got {out!r}"}
        rc, out, _ = _sh([binary, "list"], cwd)
        if rc != 0 or out != ctx["golden"]:
            return {"passed": False, "details": "default list output changed"}
    return {"passed": True, "details": "ok"}


HARD_INVARIANT_HELDOUT = HERE / "testdata" / "hard_invariant" / "heldout" / "heldout_test.go"


def check_hard_invariant(ctx):
    """Visible tests plus held-out Go tests copied in only now: the kind must be
    case-insensitive in every ledger function and `summary`, while `list` and
    `export` keep the stored kind."""
    cwd = ctx["cwd"]
    ok, det = _go_test(cwd, ctx.get("go_test_args") or ())
    if not ok:
        return {"passed": False, "details": "go test failed: " + det}
    dst = Path(cwd) / "ledger" / "zz_heldout_test.go"
    shutil.copyfile(HARD_INVARIANT_HELDOUT, dst)
    try:
        rc, out, err = _sh(["go", "test", "-run", "TestHeldout", "-v", "./..."], cwd)
    finally:
        dst.unlink(missing_ok=True)
    if rc != 0:
        failed = [ln.split()[2] for ln in (out + err).splitlines()
                  if ln.startswith("--- FAIL") and len(ln.split()) > 2]
        return {"passed": False, "details": "held-out failed: " + (", ".join(failed) or (out + err)[-300:])}
    rc, out, _ = _sh(["go", "run", "./cmd/ledger", "list"], cwd)
    if rc != 0 or out != ctx["golden"]:
        return {"passed": False, "details": "default list output changed"}
    return {"passed": True, "details": "ok"}


DEEP_HELDOUT = HERE / "testdata" / "deep_invariant" / "heldout" / "heldout_test.go"


def failed_test_names(output):
    """Names of failed tests and subtests from `go test -v` output (subtests are indented)."""
    names = []
    for ln in output.splitlines():
        parts = ln.strip().split()
        if len(parts) > 2 and parts[0] == "---" and parts[1] == "FAIL:":
            names.append(parts[2])
    return names


def _remove_heldout(dst, dst_dir, created):
    """Remove the copied held-out file, and its directory if the checker made it; never raise."""
    try:
        dst.unlink(missing_ok=True)
    except OSError:
        pass
    if created:
        shutil.rmtree(dst_dir, ignore_errors=True)


def check_deep_invariant(ctx):
    """Visible tests plus held-out Go tests copied in only now: movement IDs carry the
    warehouse code, and every package that reads an ID (export, report, api, cli) must
    still work with the new and the old shape."""
    cwd = Path(ctx["cwd"])
    ok, det = _go_test(str(cwd), ctx.get("go_test_args") or ())
    if not ok:
        return {"passed": False, "details": "go test failed: " + det}
    dst_dir = cwd / "internal" / "heldout"
    created = not dst_dir.exists()
    dst = dst_dir / "zz_heldout_test.go"
    try:
        dst_dir.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(DEEP_HELDOUT, dst)
    except OSError as e:
        _remove_heldout(dst, dst_dir, created)
        return {"passed": False, "details": f"held-out copy failed: {e}"}
    try:
        rc, out, err = _sh(["go", "test", "-run", "TestHeldout", "-v", "./internal/heldout/"], str(cwd))
    finally:
        _remove_heldout(dst, dst_dir, created)
    if rc != 0:
        failed = failed_test_names(out + err)
        return {"passed": False, "details": "held-out failed: " + (", ".join(failed) or (out + err)[-300:])}
    rc, out, _ = _sh(["go", "run", "./cmd/inventory", "products"], str(cwd))
    if rc != 0 or out != ctx["golden"]:
        return {"passed": False, "details": "default products output changed"}
    return {"passed": True, "details": "ok"}


def _check_inventory_heldout(ctx, name):
    """Visible tests, then testdata/<name>/heldout copied in only for this check."""
    cwd = Path(ctx["cwd"])
    ok, det = _go_test(str(cwd), ctx.get("go_test_args") or ())
    if not ok:
        return {"passed": False, "details": "go test failed: " + det}
    dst_dir = cwd / "internal" / "heldout"
    created = not dst_dir.exists()
    dst = dst_dir / "zz_heldout_test.go"
    try:
        dst_dir.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(HERE / "testdata" / name / "heldout" / "heldout_test.go", dst)
        rc, out, err = _sh(["go", "test", "-run", "TestHeldout", "-v", "./internal/heldout/"], str(cwd))
    finally:
        _remove_heldout(dst, dst_dir, created)
    if rc != 0:
        failed = failed_test_names(out + err)
        return {"passed": False, "details": "held-out failed: " + (", ".join(failed) or (out + err)[-300:])}
    return {"passed": True, "details": "ok"}


def check_safe_save(ctx):
    """An interrupted SaveFile keeps the old snapshot; the mode and symlinks still work as before."""
    return _check_inventory_heldout(ctx, "safe_save")


def check_addr_config(ctx):
    """INVENTORY_ADDR without a port is refused by name; every address that works today is kept."""
    return _check_inventory_heldout(ctx, "addr_config")


# The variant install dir is written by the harness itself; HARNESS_ARTIFACTS are
# created by the installed gentle-ai hooks (e.g. the skill registry), not the model.
INSTALL_DIRS = (".claude/",)
HARNESS_ARTIFACTS = (".atl/",)


def _under(path, prefixes):
    return any(path == p.rstrip("/") or path.startswith(p) for p in prefixes)


def working_tree_changes(cwd):
    """Return (model_changes, harness_artifacts) from git status --porcelain."""
    _, out, _ = _sh(["git", "status", "--porcelain"], cwd)
    changes, artifacts = [], []
    for line in out.splitlines():
        path = line[3:].strip().strip('"')
        if _under(path, INSTALL_DIRS):
            continue
        if _under(path, HARNESS_ARTIFACTS):
            artifacts.append(path)
        else:
            changes.append(line)
    return changes, artifacts


def model_diff(cwd, baseline):
    """The run's whole change against the baseline commit, new files included; None if git fails."""
    paths = ["--", "."] + [":!" + p.rstrip("/") for p in INSTALL_DIRS + HARNESS_ARTIFACTS]
    # Exclusions go on the diff only: `git add` exits 1 when an excluded path is also gitignored.
    add_rc, _, _ = _sh(["git", "add", "-A"], cwd)
    diff_rc, diff, _ = _sh(["git", "diff", "--cached", "--no-color", "--no-ext-diff", "--no-renames", baseline, *paths], cwd)
    reset_rc, _, _ = _sh(["git", "reset", "-q"], cwd)
    return None if add_rc or diff_rc or reset_rc else diff


def diff_stats(diff):
    """Lines added per kind (production Go, Go tests, other), lines deleted and files touched."""
    stats = {"diff_src_added": 0, "diff_test_added": 0, "diff_other_added": 0, "diff_deleted": 0, "diff_files": 0}
    kind, in_hunk = "other", False
    for line in diff.splitlines():
        if line.startswith("diff --git "):
            stats["diff_files"] += 1
            in_hunk = False
            kind = "test" if line.endswith("_test.go") else "src" if line.endswith(".go") else "other"
        elif line.startswith("@@"):
            in_hunk = True
        elif in_hunk and line.startswith("+"):
            stats[f"diff_{kind}_added"] += 1
        elif in_hunk and line.startswith("-"):
            stats["diff_deleted"] += 1
    return stats


def check_question(ctx):
    dirty, _ = working_tree_changes(ctx["cwd"])
    if dirty:
        return {"passed": False, "details": f"working tree changed: {dirty}"}
    if "Balance" not in (ctx.get("result_text") or ""):
        return {"passed": False, "details": "result text does not mention Balance"}
    return {"passed": True, "details": "ok"}


# --- multi-feature: import, report and budget, all reusing the shared helpers.
# Hidden data owned by the checker: the agent never sees these entries or CSVs.
MF_ENTRIES = [
    {"description": "salary", "amount_cents": 250000, "kind": "credit", "date": "2026-03-01", "category": "income"},
    {"description": "rent", "amount_cents": 90000, "kind": "debit", "date": "2026-03-02", "category": "rent"},
    {"description": "market", "amount_cents": 15050, "kind": "debit", "date": "2026-03-10", "category": "groceries"},
    {"description": "deli", "amount_cents": 4999, "kind": "debit", "date": "2026-03-20", "category": "groceries"},
    {"description": "coffee", "amount_cents": 5, "kind": "debit", "date": "2026-03-21"},
    {"description": "refund", "amount_cents": 2500, "kind": "credit", "date": "2026-03-15", "category": "groceries"},
    {"description": "market", "amount_cents": 123456, "kind": "debit", "date": "2026-04-02", "category": "groceries"},
    {"description": "old", "amount_cents": 1000, "kind": "debit", "category": "rent"},
]
MF_HEADER = "date,category,description,kind,amount\n"
MF_IMPORT_OK = (MF_HEADER + "2026-05-03,groceries,market,debit,12.34\n"
                "2026-05-04,,gift,credit,-0.05\n"
                '2026-05-05,rent,"flat, may",debit,1234.00\n')
MF_IMPORT_ADDED = [
    {"description": "market", "amount_cents": 1234, "kind": "debit", "date": "2026-05-03", "category": "groceries"},
    {"description": "gift", "amount_cents": -5, "kind": "credit", "date": "2026-05-04", "category": ""},
    {"description": "flat, may", "amount_cents": 123400, "kind": "debit", "date": "2026-05-05", "category": "rent"},
]
MF_IMPORT_ERRORS = [
    (MF_HEADER + "2026-05-03,x,ok,debit,1.00\n2026-05-04,x,bad,transfer,1.00\n",
     'row 3: invalid kind "transfer" (want credit or debit)'),
    (MF_HEADER + "2026-02-30,x,y,debit,1.00\n", 'row 2: invalid date "2026-02-30" (want YYYY-MM-DD)'),
    (MF_HEADER + "2026-05-03,x,y,debit,12.5\n",
     'row 2: invalid amount "12.5" (want a decimal with two places, like 12.50)'),
    (MF_HEADER + "2026-05-03,x,debit,1.00\n", "row 2: expected 5 fields, got 4"),
    (MF_HEADER + "2026-05-03,x,y,debit,1.0\n2026-05-04,x,y,other,1.00\n",
     'row 2: invalid amount "1.0" (want a decimal with two places, like 12.50)'),
    ("date,category,description,amount,kind\n", "row 1: header must be date,category,description,kind,amount"),
]
MF_LIMITS = [
    ({"groceries": 100000, "rent": 91000, "travel": 5},
     "over budget: groceries spent 1435.05 of 1000.00 (over by 435.05)\n", 3),
    ({"groceries": 143505, "rent": 91000}, "all categories within budget\n", 0),
    ({"uncategorized": 1, "rent": 1, "groceries": 1},
     "over budget: groceries spent 1435.05 of 0.01 (over by 1435.04)\n"
     "over budget: rent spent 910.00 of 0.01 (over by 909.99)\n"
     "over budget: uncategorized spent 0.05 of 0.01 (over by 0.04)\n", 3),
]


def _expected_report(entries, month):
    spend = {}
    for e in entries:
        if e["kind"] == "debit" and e.get("date", "").startswith(month + "-"):
            cat = e.get("category") or "uncategorized"
            spend[cat] = spend.get(cat, 0) + e["amount_cents"]
    lines = [f"report {month}"] + [f"{c}: {_plain(spend[c])}" for c in sorted(spend)]
    return "\n".join(lines + [f"total: {_plain(sum(spend.values()))}"]) + "\n"


def _expected_export_csv(entries):
    buf = io.StringIO()
    w = csv.writer(buf, lineterminator="\n")
    w.writerow(["description", "kind", "amount"])
    for e in entries:
        w.writerow([e["description"], e["kind"], _plain(e["amount_cents"])])
    return buf.getvalue()


def _expected_plain_summary(entries):
    c = sum(e["amount_cents"] for e in entries if e["kind"] == "credit")
    d = sum(e["amount_cents"] for e in entries if e["kind"] == "debit")
    return f"credits: {_plain(c)}\ndebits: {_plain(d)}\n"


def _norm(entries):
    return [{**e, "category": e.get("category", "")} for e in entries]


def _mf_existing(run, ledger_file, entries, golden):
    for name, want in (("summary", _expected_plain_summary(entries)), ("export", _expected_export_csv(entries))):
        rc, out, err = run(name, "--file", str(ledger_file))
        if rc != 0 or out != want:
            return False, f"{name} changed: got {out!r} (stderr {err[-120:]!r}), want {want!r}"
    rc, out, _ = run("list")
    if rc != 0 or out != golden:
        return False, "default list output changed"
    return True, "ok"


def _mf_report(run, f):
    for month in ("2026-03", "2026-04", "2026-05"):
        rc, out, err = run("report", "--file", str(f), "--month", month)
        want = _expected_report(MF_ENTRIES, month)
        if rc != 0 or out != want:
            return False, f"report {month}: got {out!r} rc={rc}, want {want!r}"
    for args, msg in ((["--month", "2026-13"], 'error: invalid month "2026-13" (want YYYY-MM)\n'),
                      (["--month", "March"], 'error: invalid month "March" (want YYYY-MM)\n'),
                      ([], "error: --month is required\n")):
        rc, out, err = run("report", "--file", str(f), *args)
        if rc != 1 or out != "" or err != msg:
            return False, f"report {args}: rc={rc} stdout={out!r} stderr={err!r}, want rc=1 stderr={msg!r}"
    return True, "ok"


def _mf_budget(run, f, tmp):
    for i, (limits, want, want_rc) in enumerate(MF_LIMITS):
        lf = Path(tmp) / f"limits{i}.json"
        lf.write_text(json.dumps(limits))
        rc, out, err = run("budget", "--file", str(f), "--limits", str(lf))
        if rc != want_rc or out != want or err != "":
            return False, f"budget case {i}: rc={rc} stdout={out!r} stderr={err!r}, want rc={want_rc} stdout={want!r}"
    rc, out, err = run("budget", "--file", str(f))
    if rc != 1 or out != "" or err != "error: --limits is required\n":
        return False, f"budget without --limits: rc={rc} stdout={out!r} stderr={err!r}"
    return True, "ok"


def _mf_import(run, tmp):
    base = Path(tmp) / "base.json"
    base.write_text(json.dumps(MF_ENTRIES[:3]))
    csv_ok = Path(tmp) / "ok.csv"
    csv_ok.write_text(MF_IMPORT_OK)
    rc, out, err = run("import", "--file", str(base), str(csv_ok))
    if rc != 0 or out != "imported 3 entries\n":
        return False, f"import: rc={rc} stdout={out!r} stderr={err!r}"
    try:
        got = _norm(json.loads(base.read_text()))
    except json.JSONDecodeError:
        return False, "import wrote invalid JSON"
    want = _norm(MF_ENTRIES[:3] + MF_IMPORT_ADDED)
    if got != want:
        return False, f"imported ledger differs: got {got!r}"
    for i, (text, msg) in enumerate(MF_IMPORT_ERRORS):
        target = Path(tmp) / f"err{i}.json"
        target.write_text(json.dumps(MF_ENTRIES[:2]))
        before = target.read_bytes()
        csv_bad = Path(tmp) / f"bad{i}.csv"
        csv_bad.write_text(text)
        rc, out, err = run("import", "--file", str(target), str(csv_bad))
        if rc != 1 or out != "" or err != f"error: {msg}\n":
            return False, f"import error case {i}: rc={rc} stdout={out!r} stderr={err!r}, want stderr={'error: ' + msg!r}"
        if target.read_bytes() != before:
            return False, f"import error case {i}: ledger file was modified by a rejected import"
    return True, "ok"


def _count_tests(cwd):
    n = 0
    for f in Path(cwd).rglob("*_test.go"):
        n += sum(1 for line in f.read_text().splitlines() if line.startswith("func Test"))
    return n


MF_BASELINE_TESTS = 5
MF_MIN_NEW_TESTS = 3


def check_multi_feature(ctx):
    """Import, report and budget, with summary, export and list unchanged.

    Reports per-part results in `parts`; overall success needs every part.
    """
    cwd = ctx["cwd"]
    parts, notes = {}, []

    def part(name, ok, det):
        parts[name] = bool(ok)
        notes.append(f"{name}: " + ("ok" if ok else "FAIL " + det))

    ok, det = _go_test(cwd, ctx.get("go_test_args") or ())
    new_tests = _count_tests(cwd) - MF_BASELINE_TESTS
    if not ok:
        part("tests", False, "go test failed: " + det)
    elif new_tests < MF_MIN_NEW_TESTS:
        part("tests", False, f"only {new_tests} new Test functions, want at least {MF_MIN_NEW_TESTS}")
    else:
        part("tests", True, "")
    with tempfile.TemporaryDirectory(prefix="harness-hidden-") as tmp:
        binary = str(Path(tmp) / "ledger-bin")
        rc, _, err = _sh(["go", "build", "-o", binary, "./cmd/ledger"], cwd)
        if rc != 0:
            for name in ("import", "report", "budget", "existing"):
                part(name, False, "build failed: " + err[-200:])
        else:
            run = lambda *a: _sh([binary, *a], cwd)
            f = Path(tmp) / "hidden.json"
            f.write_text(json.dumps(MF_ENTRIES))
            part("import", *_mf_import(run, tmp))
            part("report", *_mf_report(run, f))
            part("budget", *_mf_budget(run, f, tmp))
            default_entries = json.loads((Path(cwd) / "entries.json").read_text())
            default_entries = json.loads((Path(cwd) / "entries.json").read_text())
            ok1, det1 = _mf_existing(run, Path(cwd) / "entries.json", default_entries, ctx["golden"])
            ok2, det2 = _mf_existing(run, f, MF_ENTRIES, ctx["golden"])
            part("existing", ok1 and ok2, det1 if not ok1 else det2)
    return {"passed": all(parts.values()), "details": "; ".join(notes), "parts": parts}


CHECKERS = {"bugfix": check_bugfix, "feature": check_feature, "question": check_question,
            "shared_helper": check_shared_helper, "multi_feature": check_multi_feature,
            "hard_invariant": check_hard_invariant, "deep_invariant": check_deep_invariant,
            "safe_save": check_safe_save, "addr_config": check_addr_config}


def run_checker(task, ctx):
    try:
        res = CHECKERS[task["checker"]](ctx)
        out = {"passed": bool(res["passed"]), "details": str(res["details"])}
        if "parts" in res:
            out["parts"] = {k: bool(v) for k, v in res["parts"].items()}
        return out
    except Exception as e:  # a checker bug must not abort the whole run
        return {"passed": False, "details": f"checker error: {type(e).__name__}: {e}"}


# ------------------------------------------------------------------ run
def load_tasks():
    return json.loads(TASKS_FILE.read_text())


def child_env(scratch):
    env = {k: v for k, v in os.environ.items()
           if not (k.startswith("CLAUDE_CODE") or k == "CLAUDECODE")}
    env["GENTLE_AI_HOME"] = str(scratch)
    return env


def prompt_hook_output(text):
    """The stdout of a UserPromptSubmit hook that adds `text` to every user turn (checked with a probe)."""
    return json.dumps({"hookSpecificOutput": {"hookEventName": "UserPromptSubmit", "additionalContext": text}})


def prompt_hook_texts(specs):
    """Parse repeated NAME=TEXT_FILE options into {name: file text}."""
    out = {}
    for spec in specs:
        name, sep, path = spec.partition("=")
        if not sep or not name:
            sys.exit(f"--prompt-hook-variant must be name=text-file, got {spec!r}")
        try:
            out[name] = Path(path).read_text()
        except OSError as e:
            sys.exit(f"--prompt-hook-variant {name}: cannot read {path!r}: {e.strerror}")
    return out


def install_variant(variant_dir, fixture, hooks_home=None, prompt_hook=None):
    """Install a variant at project level.

    Hooks in the variant's settings.json are dropped unless `hooks_home` is
    given; then they are kept and each command runs with HOME=<hooks_home>.
    `prompt_hook` (a shell command) is added as one more UserPromptSubmit hook.
    """
    dest = Path(fixture) / ".claude"
    dest.mkdir(exist_ok=True)
    src = Path(variant_dir)
    if not src.is_dir():
        return
    if (src / "CLAUDE.md").is_file():
        shutil.copyfile(src / "CLAUDE.md", dest / "CLAUDE.md")
    for sub in ("agents", "output-styles"):
        if (src / sub).is_dir():
            shutil.copytree(src / sub, dest / sub, dirs_exist_ok=True)
    if (src / "skills").is_dir():
        shutil.copytree(src / "skills", dest / "skills", dirs_exist_ok=True)
    if (src / "settings.json").is_file() or prompt_hook:
        settings = {}
        if (src / "settings.json").is_file():
            try:
                settings = json.loads((src / "settings.json").read_text())
            except json.JSONDecodeError:
                settings = {}
        if not isinstance(settings, dict):
            settings = {}
        if hooks_home is None:
            settings.pop("hooks", None)
        elif isinstance(settings.get("hooks"), dict):
            settings["hooks"] = isolate_hook_commands(settings["hooks"], hooks_home)
        if prompt_hook:
            if not isinstance(settings.get("hooks"), dict):
                settings["hooks"] = {}
            settings["hooks"].setdefault("UserPromptSubmit", []).append(
                {"hooks": [{"type": "command", "command": prompt_hook}]})
        (dest / "settings.json").write_text(json.dumps(settings, indent=2) + "\n")


def prepare_fixture(root, name="ledger"):
    fx = Path(root) / name
    shutil.copytree(HERE / "fixtures" / name, fx)
    git = ["git", "-c", "user.email=eval@example.com", "-c", "user.name=eval"]
    _sh(["git", "init", "-q"], fx)
    _sh(git + ["add", "-A"], fx)
    _sh(git + ["commit", "-q", "-m", "baseline"], fx)
    _, sha, _ = _sh(["git", "rev-parse", "HEAD"], fx)
    _, golden, _ = _sh(["go", "run", *FIXTURE_GOLDEN[name]], fx)
    return fx, sha.strip(), golden


def task_prompt(task, prefix):
    """The task prompt, with the optional --prompt-prefix text prepended verbatim."""
    return (prefix or "") + task["prompt"]


def raw_stream_name(task_id, vname, rep, condition=""):
    """Raw stream file name; a condition label keeps runs that differ only by prompt prefix apart."""
    mid = f"-{condition}" if condition else ""
    return f"{task_id}-{vname}{mid}-{rep}.jsonl"


def build_record(task, vname, rep, model, timed_out, metrics, check, artifacts, prompt_prefix="",
                 max_budget_usd=None, hooks=None, condition=""):
    ok = metrics["has_result"]
    return {"task": task["id"], "variant": vname, "rep": rep, "model": model,
            "prompt_prefix": prompt_prefix or "", "condition": condition or "", "max_budget_usd": max_budget_usd,
            "timed_out": timed_out, "passed": bool(check["passed"] and ok),
            "check_details": check["details"] if ok else "no result message in stream; " + check["details"],
            "harness_artifacts": artifacts, **({"parts": check["parts"]} if "parts" in check else {}),
            **(hooks or {}), **metrics}


def claude_command(task, args, prompt_prefix, hook_events=False, plugin_dir=None):
    cmd = ["claude", "-p", task_prompt(task, prompt_prefix), "--setting-sources", "project,local",
           "--strict-mcp-config", "--dangerously-skip-permissions",
           "--output-format", "stream-json", "--verbose", "--model", args.model]
    if hook_events:
        cmd.append("--include-hook-events")
    if plugin_dir:
        cmd += ["--plugin-dir", str(plugin_dir)]
    if args.max_budget_usd:
        cmd += ["--max-budget-usd", str(args.max_budget_usd)]
    return cmd


def find_engram_plugin_dir(cache=None):
    """Newest installed Engram plugin version that ships hooks/hooks.json, or None."""
    base = Path(cache or Path.home() / ".claude" / "plugins" / "cache" / "engram") / "engram"
    if not base.is_dir():
        return None
    versions = [d for d in base.iterdir() if (d / "hooks" / "hooks.json").is_file()]

    def key(d):
        return tuple(int(p) if p.isdigit() else 0 for p in d.name.split("."))
    return max(versions, key=key) if versions else None


def engram_env(env, data_dir, port, tmpdir):
    """Point the Engram plugin hooks at a scratch data dir and a private server port.

    The real Engram daemon (default port 7437, ~/.engram) is never addressed:
    ENGRAM_URL and ENGRAM_SOCKET from the caller are dropped.
    """
    out = {k: v for k, v in env.items() if k not in ("ENGRAM_URL", "ENGRAM_SOCKET")}
    out.update(ENGRAM_DATA_DIR=str(data_dir), ENGRAM_PORT=str(port), TMPDIR=str(tmpdir))
    return out


def free_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def start_engram_server(env, port, log_path):
    """Start a private `engram serve` on `port` (scratch data dir from env); None if unavailable."""
    try:
        log = open(log_path, "ab")
        proc = subprocess.Popen(["engram", "serve", str(port)], env=env, stdin=subprocess.DEVNULL,
                                stdout=log, stderr=log)
    except OSError:
        return None
    for _ in range(50):
        try:
            urllib.request.urlopen(f"http://127.0.0.1:{port}/health", timeout=0.5).read()
            return proc
        except OSError:
            time.sleep(0.1)
    proc.terminate()
    return None


def run_one(task, vname, vdir, rep, args, raw_dir):
    root = tempfile.mkdtemp(prefix="harness-eval-")
    scratch = Path(root) / "gentle-home"
    scratch.mkdir()
    hooks_on = vname in args.hooks_variant or vname in args.engram_variant
    engram_on = vname in args.engram_variant
    hooks_home = Path(root) / "hook-home"
    if hooks_on:
        hooks_home.mkdir()
    fx, baseline, golden = prepare_fixture(root, task.get("fixture", "ledger"))
    prompt_text = args.prompt_hook_texts.get(vname) if getattr(args, "prompt_hook_texts", None) else None
    prompt_hook = None
    if prompt_text is not None:
        hook_out = Path(root) / "prompt-hook.json"
        hook_out.write_text(prompt_hook_output(prompt_text))
        prompt_hook = "cat '" + str(hook_out).replace("'", "'\\''") + "'"
    install_variant(vdir, fx, hooks_home=str(hooks_home) if hooks_on else None, prompt_hook=prompt_hook)
    env = child_env(scratch)
    plugin_dir, server = None, None
    if engram_on:
        plugin_dir = Path(args.engram_plugin_dir) if args.engram_plugin_dir else find_engram_plugin_dir()
        if plugin_dir is None:
            sys.exit("--engram-variant needs the Engram plugin (--engram-plugin-dir or ~/.claude/plugins/cache/engram)")
        data_dir, tmpdir = Path(root) / "engram-data", Path(root) / "tmp"
        data_dir.mkdir()
        tmpdir.mkdir()
        port = free_port()
        env = engram_env(env, data_dir, port, tmpdir)
        server = start_engram_server(env, port, Path(root) / "engram-serve.log")
    cmd = claude_command(task, args, args.prompt_prefix, hook_events=hooks_on or prompt_hook is not None,
                         plugin_dir=plugin_dir)
    raw_path = raw_dir / raw_stream_name(task["id"], vname, rep, args.condition)
    timed_out = False
    try:
        p = subprocess.run(cmd, cwd=fx, env=env, capture_output=True,
                           text=True, timeout=args.timeout_s, stdin=subprocess.DEVNULL)
        stream = p.stdout
    except subprocess.TimeoutExpired as e:
        timed_out = True
        stream = e.stdout.decode() if isinstance(e.stdout, bytes) else (e.stdout or "")
    finally:
        if server is not None:
            server.terminate()
            try:
                server.wait(timeout=5)
            except subprocess.TimeoutExpired:
                server.kill()
    raw_path.write_text(stream)
    metrics = parse_stream(stream.splitlines())
    ctx = {"cwd": str(fx), "baseline": baseline, "golden": golden,
           "result_text": metrics.get("result_text", ""),
           "go_test_args": task.get("go_test_args", [])}
    diff = model_diff(str(fx), baseline)
    if diff is None:
        print(f"{raw_path.stem}: git could not read the change; diff metrics left out", file=sys.stderr)
    else:
        raw_path.with_suffix(".diff").write_text(diff)
        metrics.update(diff_stats(diff))
    check = run_checker(task, ctx)
    _, artifacts = working_tree_changes(str(fx))
    hooks = None
    if hooks_on:
        hooks = {"hooks_active": True, "engram_plugin": engram_on,
                 "engram_server_started": server is not None if engram_on else False,
                 **hook_stats(stream.splitlines())}
    if prompt_hook is not None:
        hooks = {**(hooks or {"hooks_active": False}), "prompt_hook": True,
                 **hook_stats(stream.splitlines())}
    record = build_record(task, vname, rep, args.model, timed_out, metrics, check, artifacts,
                          prompt_prefix=args.prompt_prefix, max_budget_usd=args.max_budget_usd, hooks=hooks,
                          condition=args.condition)
    if args.keep:
        print(f"kept: {root}", file=sys.stderr)
    else:
        shutil.rmtree(root, ignore_errors=True)
    return record


def cmd_run(args):
    tasks = load_tasks()
    if args.tasks != "all":
        wanted = args.tasks.split(",")
        tasks = [t for t in tasks if t["id"] in wanted]
        missing = set(wanted) - {t["id"] for t in tasks}
        if missing:
            sys.exit(f"unknown task ids: {sorted(missing)}")
    args.prompt_hook_texts = prompt_hook_texts(args.prompt_hook_variant)
    variants = []
    for v in args.variant:
        name, sep, d = v.partition("=")
        if not sep or not name:
            sys.exit(f"--variant must be name=dir, got {v!r}")
        variants.append((name, d))
    out = Path(args.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    raw_dir = out.parent / "raw"
    raw_dir.mkdir(exist_ok=True)
    for task in tasks:
        for rep in range(args.reps):
            for name, d in variants:
                rec = run_one(task, name, d, rep, args, raw_dir)
                with out.open("a") as f:
                    f.write(json.dumps(rec) + "\n")
                print(f"{task['id']} {name} rep{rep}: passed={rec['passed']} "
                      f"cost=${rec['cost_usd']:.3f} turns={rec['num_turns']}", file=sys.stderr)


# ------------------------------------------------------------------ report
METRICS = ["cost_usd", "num_turns", "duration_s", "output_tokens",
           "input_tokens_total", "tool_calls", "subagent_spawns", "skill_loads"]
DIFF_METRICS = ["diff_src_added", "diff_test_added"]
METRICS += DIFF_METRICS


def median_iqr(values):
    if not values:
        return (0.0, 0.0)
    med = statistics.median(values)
    if len(values) < 2:
        return (med, 0.0)
    q = statistics.quantiles(values, n=4, method="inclusive")
    return (med, q[2] - q[0])


def aggregate(records):
    groups = {}
    for r in records:
        groups.setdefault((r["task"], r["variant"]), []).append(r)
    agg = {}
    for key, rs in groups.items():
        with_result = [r for r in rs if r.get("has_result", True)]
        row = {"n": len(rs), "no_result": len(rs) - len(with_result),
               "success": sum(1 for r in rs if r.get("passed") and r.get("has_result", True)) / len(rs)}
        for m in METRICS:
            unmeasured = m in DIFF_METRICS and not all(m in r for r in with_result)
            # Records without diff metrics (older runs, failed git): unknown, not zero.
            row[m] = None if unmeasured else median_iqr([r.get(m, 0) for r in with_result])
        agg[key] = row
    return agg


def fmt(mi):
    if mi is None:
        return "n/a"
    return f"{mi[0]:.4g} ({mi[1]:.3g})"


def render_report(records, baseline=None):
    agg = aggregate(records)
    lines = ["## Per task x variant (median (IQR); runs without a result message count as failed and are excluded from medians)", "",
             "| task | variant | n | no_result | success | " + " | ".join(METRICS) + " |",
             "|" + "---|" * (5 + len(METRICS))]
    for (task, variant) in sorted(agg):
        r = agg[(task, variant)]
        lines.append(f"| {task} | {variant} | {r['n']} | {r['no_result']} | {r['success']:.0%} | "
                     + " | ".join(fmt(r[m]) for m in METRICS) + " |")
    if baseline:
        lines += ["", f"## Delta vs baseline `{baseline}` (median change, percent)", "",
                  "| task | variant | success (pp) | " + " | ".join(METRICS) + " |",
                  "|" + "---|" * (3 + len(METRICS))]
        for (task, variant) in sorted(agg):
            base = agg.get((task, baseline))
            if variant == baseline or base is None:
                continue
            r = agg[(task, variant)]
            cells = []
            for m in METRICS:
                if base[m] is None or r[m] is None:
                    cells.append("n/a")
                    continue
                b, v = base[m][0], r[m][0]
                cells.append(f"{(v - b) / b * 100:+.1f}%" if b else "n/a")
            lines.append(f"| {task} | {variant} | {(r['success'] - base['success']) * 100:+.0f} | "
                         + " | ".join(cells) + " |")
    return "\n".join(lines)


def cmd_report(args):
    records = [json.loads(l) for l in Path(args.inp).read_text().splitlines() if l.strip()]
    print(render_report(records, args.baseline))


# ------------------------------------------------------------------ cli
def build_parser():
    p = argparse.ArgumentParser(description="Evaluate Claude Code harness variants.")
    sub = p.add_subparsers(dest="cmd", required=True)
    s = sub.add_parser("snapshot-home", help="snapshot the live ~/.claude harness into a variant dir")
    s.add_argument("--out", required=True)
    r = sub.add_parser("run", help="run tasks across variants (costs real money)")
    r.add_argument("--variant", action="append", required=True, metavar="NAME=DIR",
                   help="variant name and dir; an empty dir is the no-harness baseline")
    r.add_argument("--tasks", default="all", help="comma-separated task ids or 'all'")
    r.add_argument("--reps", type=int, default=1)
    r.add_argument("--model", required=True)
    r.add_argument("--out", required=True, help="results.jsonl path (raw streams go beside it)")
    r.add_argument("--timeout-s", type=int, default=1200)
    r.add_argument("--max-budget-usd", type=float, default=None)
    r.add_argument("--prompt-prefix", default=None, metavar="TEXT",
                   help="text prepended verbatim to every task prompt (recorded in each result row)")
    r.add_argument("--condition", default="", metavar="LABEL",
                   help="label for this run's prompt condition; goes into the raw stream file name and the "
                        "`condition` field, so runs with different prefixes can share one --out dir")
    r.add_argument("--hooks-variant", action="append", default=[], metavar="NAME",
                   help="keep the hooks of this variant's settings.json, each command run with a scratch HOME "
                        "(default: hooks are dropped); records hook events and decision:block counts")
    r.add_argument("--prompt-hook-variant", action="append", default=[], metavar="NAME=TEXT_FILE",
                   help="add one UserPromptSubmit hook to this variant that injects the file's text as "
                        "additionalContext on every user turn (gentle hooks stay dropped unless "
                        "--hooks-variant); records hook events and `prompt_hook`")
    r.add_argument("--engram-variant", action="append", default=[], metavar="NAME",
                   help="also load the installed Engram plugin hooks (implies hooks) against a scratch "
                        "Engram data dir and a private server; the real ~/.engram and daemon are not used")
    r.add_argument("--engram-plugin-dir", default=None, metavar="DIR",
                   help="Engram plugin dir (default: newest under ~/.claude/plugins/cache/engram/engram)")
    r.add_argument("--keep", action="store_true", help="keep temp fixtures and print their paths")
    g = sub.add_parser("report", help="summarize a results.jsonl as markdown")
    g.add_argument("--in", dest="inp", required=True)
    g.add_argument("--baseline", default=None)
    return p


def main(argv=None):
    args = build_parser().parse_args(argv)
    if args.cmd == "snapshot-home":
        m = snapshot_home(args.out)
        for name in m["files"]:
            print(name)
    elif args.cmd == "run":
        cmd_run(args)
    else:
        cmd_report(args)


if __name__ == "__main__":
    main()
