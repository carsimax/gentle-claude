#!/usr/bin/env python3
"""Model-in-the-loop evaluation of agent harness variants (Claude Code).

Stdlib only. Run with `python3 -I harness_eval.py --help`.
"""
import argparse
import hashlib
import json
import os
import shutil
import statistics
import subprocess
import sys
import tempfile
import time
from collections import Counter
from pathlib import Path

HERE = Path(__file__).resolve().parent
FIXTURE = HERE / "fixtures" / "ledger"
TASKS_FILE = HERE / "tasks.json"


# --------------------------------------------------------------- snapshot-home
def _sha256(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def _is_gentle_hook(hook):
    return isinstance(hook, dict) and "gentle-ai" in str(hook.get("command", ""))


def filter_hooks(hooks):
    """Keep only hooks whose command invokes gentle-ai, preserving event/matcher structure."""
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


# ------------------------------------------------------------ stream parsing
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


def check_question(ctx):
    dirty, _ = working_tree_changes(ctx["cwd"])
    if dirty:
        return {"passed": False, "details": f"working tree changed: {dirty}"}
    if "Balance" not in (ctx.get("result_text") or ""):
        return {"passed": False, "details": "result text does not mention Balance"}
    return {"passed": True, "details": "ok"}


CHECKERS = {"bugfix": check_bugfix, "feature": check_feature, "question": check_question,
            "shared_helper": check_shared_helper}


def run_checker(task, ctx):
    try:
        res = CHECKERS[task["checker"]](ctx)
        return {"passed": bool(res["passed"]), "details": str(res["details"])}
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


def install_variant(variant_dir, fixture):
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
    if (src / "settings.json").is_file():
        shutil.copyfile(src / "settings.json", dest / "settings.json")


def prepare_fixture(root):
    fx = Path(root) / "ledger"
    shutil.copytree(FIXTURE, fx)
    git = ["git", "-c", "user.email=eval@example.com", "-c", "user.name=eval"]
    _sh(["git", "init", "-q"], fx)
    _sh(git + ["add", "-A"], fx)
    _sh(git + ["commit", "-q", "-m", "baseline"], fx)
    _, sha, _ = _sh(["git", "rev-parse", "HEAD"], fx)
    _, golden, _ = _sh(["go", "run", "./cmd/ledger", "list"], fx)
    return fx, sha.strip(), golden


def task_prompt(task, prefix):
    """The task prompt, with the optional --prompt-prefix text prepended verbatim."""
    return (prefix or "") + task["prompt"]


def build_record(task, vname, rep, model, timed_out, metrics, check, artifacts, prompt_prefix=""):
    ok = metrics["has_result"]
    return {"task": task["id"], "variant": vname, "rep": rep, "model": model,
            "prompt_prefix": prompt_prefix or "", "timed_out": timed_out, "passed": bool(check["passed"] and ok),
            "check_details": check["details"] if ok else "no result message in stream; " + check["details"],
            "harness_artifacts": artifacts, **metrics}


def run_one(task, vname, vdir, rep, args, raw_dir):
    root = tempfile.mkdtemp(prefix="harness-eval-")
    scratch = Path(root) / "gentle-home"
    scratch.mkdir()
    fx, baseline, golden = prepare_fixture(root)
    install_variant(vdir, fx)
    cmd = ["claude", "-p", task_prompt(task, args.prompt_prefix), "--setting-sources", "project,local",
           "--strict-mcp-config", "--dangerously-skip-permissions",
           "--output-format", "stream-json", "--verbose", "--model", args.model]
    if args.max_budget_usd:
        cmd += ["--max-budget-usd", str(args.max_budget_usd)]
    raw_path = raw_dir / f"{task['id']}-{vname}-{rep}.jsonl"
    timed_out = False
    try:
        p = subprocess.run(cmd, cwd=fx, env=child_env(scratch), capture_output=True,
                           text=True, timeout=args.timeout_s, stdin=subprocess.DEVNULL)
        stream = p.stdout
    except subprocess.TimeoutExpired as e:
        timed_out = True
        stream = e.stdout.decode() if isinstance(e.stdout, bytes) else (e.stdout or "")
    raw_path.write_text(stream)
    metrics = parse_stream(stream.splitlines())
    ctx = {"cwd": str(fx), "baseline": baseline, "golden": golden,
           "result_text": metrics.get("result_text", ""),
           "go_test_args": task.get("go_test_args", [])}
    check = run_checker(task, ctx)
    _, artifacts = working_tree_changes(str(fx))
    record = build_record(task, vname, rep, args.model, timed_out, metrics, check, artifacts,
                          prompt_prefix=args.prompt_prefix)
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
           "input_tokens_total", "tool_calls", "subagent_spawns"]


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
            row[m] = median_iqr([r.get(m, 0) for r in with_result])
        agg[key] = row
    return agg


def fmt(mi):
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
