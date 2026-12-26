import json
import os
import shutil
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import harness_eval as he  # noqa: E402


class ParseStreamTest(unittest.TestCase):
    def setUp(self):
        lines = (HERE / "testdata" / "sample_stream.jsonl").read_text().splitlines()
        self.m = he.parse_stream(lines)

    def test_tool_counts_include_subagent_threads(self):
        self.assertEqual(self.m["tools"], {"Read": 2, "Agent": 1, "Grep": 1, "Task": 1, "Edit": 1})
        self.assertEqual(self.m["tool_calls"], 6)

    def test_spawns(self):
        self.assertEqual(self.m["subagent_spawns"], 2)
        self.assertEqual(self.m["subagent_types"], ["gentle-ai-explore", "gentle-ai-worker"])

    def test_result_fields(self):
        self.assertEqual(self.m["cost_usd"], 0.5)
        self.assertEqual(self.m["num_turns"], 4)
        self.assertEqual(self.m["duration_s"], 12.5)
        self.assertEqual(self.m["output_tokens"], 50)
        self.assertEqual(self.m["input_tokens_total"], 2400)
        self.assertFalse(self.m["is_error"])
        self.assertEqual(self.m["stop_reason"], "end_turn")
        self.assertIn("Balance", self.m["result_text"])

    def test_missing_result_is_error(self):
        m = he.parse_stream(['{"type":"assistant","message":{"content":[]}}'])
        self.assertTrue(m["is_error"])
        self.assertFalse(m["has_result"])


class ReportTest(unittest.TestCase):
    def rec(self, variant, cost, passed=True):
        r = {"task": "bugfix", "variant": variant, "passed": passed}
        r.update({m: 0 for m in he.METRICS})
        r["cost_usd"] = cost
        return r

    def test_median_iqr(self):
        self.assertEqual(he.median_iqr([1, 2, 3, 4, 5]), (3, 2))
        self.assertEqual(he.median_iqr([7]), (7, 0.0))

    def test_aggregate_and_delta(self):
        recs = [self.rec("none", c) for c in (1, 2, 3)] + \
               [self.rec("current", c, passed=(c != 4)) for c in (2, 4, 6)]
        agg = he.aggregate(recs)
        self.assertEqual(agg[("bugfix", "none")]["cost_usd"][0], 2)
        self.assertAlmostEqual(agg[("bugfix", "current")]["success"], 2 / 3)
        out = he.render_report(recs, baseline="none")
        self.assertIn("| bugfix | current | 3 |", out)
        self.assertIn("+100.0%", out)


    def test_record_persists_result_text_and_fails_without_result(self):
        lines = (HERE / "testdata" / "sample_stream.jsonl").read_text().splitlines()
        m = he.parse_stream(lines)
        rec = he.build_record({"id": "question"}, "v", 0, "m", False, m,
                              {"passed": True, "details": "ok"}, [".atl/"])
        self.assertIn("Balance", rec["result_text"])
        self.assertTrue(rec["passed"])
        self.assertEqual(rec["harness_artifacts"], [".atl/"])
        m = he.parse_stream([])
        rec = he.build_record({"id": "question"}, "v", 0, "m", False, m,
                              {"passed": True, "details": "ok"}, [])
        self.assertFalse(rec["passed"])
        self.assertFalse(rec["has_result"])

    def test_report_separates_runs_without_result(self):
        recs = [self.rec("v", c) for c in (2, 4)]
        bad = self.rec("v", 0)
        bad.update(has_result=False, passed=False)
        recs.append(bad)
        agg = he.aggregate(recs)[("bugfix", "v")]
        self.assertEqual(agg["n"], 3)
        self.assertEqual(agg["no_result"], 1)
        self.assertEqual(agg["cost_usd"][0], 3)
        self.assertAlmostEqual(agg["success"], 2 / 3)
        self.assertIn("| bugfix | v | 3 | 1 |", he.render_report(recs))


class PromptPrefixTest(unittest.TestCase):
    def test_prefix_is_prepended_and_recorded(self):
        task = {"id": "feature", "prompt": "Add a flag."}
        self.assertEqual(he.task_prompt(task, None), "Add a flag.")
        self.assertEqual(he.task_prompt(task, ""), "Add a flag.")
        self.assertEqual(he.task_prompt(task, "Use the skill. "), "Use the skill. Add a flag.")
        m = he.parse_stream((HERE / "testdata" / "sample_stream.jsonl").read_text().splitlines())
        check = {"passed": True, "details": "ok"}
        rec = he.build_record(task, "v", 0, "m", False, m, check, [], prompt_prefix="Use the skill. ")
        self.assertEqual(rec["prompt_prefix"], "Use the skill. ")
        rec = he.build_record(task, "v", 0, "m", False, m, check, [])
        self.assertEqual(rec["prompt_prefix"], "")

    def test_run_parser_accepts_prompt_prefix_and_defaults_to_none(self):
        base = ["run", "--variant", "a=/x", "--model", "m", "--out", "/o"]
        self.assertIsNone(he.build_parser().parse_args(base).prompt_prefix)
        args = he.build_parser().parse_args(base + ["--prompt-prefix", "Hi. "])
        self.assertEqual(args.prompt_prefix, "Hi. ")


class ConditionTest(unittest.TestCase):
    base = ["run", "--variant", "a=/x", "--model", "m", "--out", "/o"]

    def test_parser_defaults_to_empty_and_accepts_label(self):
        self.assertEqual(he.build_parser().parse_args(self.base).condition, "")
        args = he.build_parser().parse_args(self.base + ["--condition", "lean"])
        self.assertEqual(args.condition, "lean")

    def test_raw_stream_name_keeps_old_name_when_empty(self):
        self.assertEqual(he.raw_stream_name("bugfix", "cur", 2, ""), "bugfix-cur-2.jsonl")
        self.assertEqual(he.raw_stream_name("bugfix", "cur", 2), "bugfix-cur-2.jsonl")

    def test_raw_stream_names_differ_per_condition(self):
        names = {he.raw_stream_name("bugfix", "cur", 0, c) for c in ("", "none", "lean")}
        self.assertEqual(len(names), 3)
        self.assertEqual(he.raw_stream_name("bugfix", "cur", 0, "lean"), "bugfix-cur-lean-0.jsonl")

    def test_record_carries_condition(self):
        m = he.parse_stream((HERE / "testdata" / "sample_stream.jsonl").read_text().splitlines())
        check = {"passed": True, "details": "ok"}
        rec = he.build_record({"id": "t"}, "v", 0, "m", False, m, check, [], condition="lean")
        self.assertEqual(rec["condition"], "lean")
        rec = he.build_record({"id": "t"}, "v", 0, "m", False, m, check, [])
        self.assertEqual(rec["condition"], "")
        self.assertEqual(rec["prompt_prefix"], "")


class SnapshotHomeTest(unittest.TestCase):
    def test_copies_only_listed_files(self):
        tmp = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, tmp, True)
        home, out = tmp / "home", tmp / "out"
        c = home / ".claude"
        (c / "agents").mkdir(parents=True)
        (c / "output-styles").mkdir()
        (c / "plugins").mkdir()
        (c / "CLAUDE.md").write_text("rules")
        (c / "agents" / "a.md").write_text("agent")
        (c / "agents" / "notes.txt").write_text("skip")
        (c / "output-styles" / "s.md").write_text("style")
        (c / "plugins" / "p.json").write_text("{}")
        (c / ".credentials.json").write_text("secret")
        (c / "settings.json").write_text(json.dumps({
            "outputStyle": "Gentleman", "env": {"TOKEN": "x"},
            "mcpServers": {"m": {}},
            "hooks": {"SessionStart": [
                {"matcher": "startup", "hooks": [
                    {"type": "command", "command": "gentle-ai hook start"},
                    {"type": "command", "command": "other-tool run"}]},
                {"hooks": [{"type": "command", "command": "other-tool"}]}]}}))
        old = os.environ.get("HOME")
        os.environ["HOME"] = str(home)
        try:
            he.main(["snapshot-home", "--out", str(out)])
        finally:
            os.environ["HOME"] = old
        files = sorted(str(p.relative_to(out)) for p in out.rglob("*") if p.is_file())
        self.assertEqual(files, ["CLAUDE.md", "MANIFEST.json", "agents/a.md",
                                 "output-styles/s.md", "settings.json"])
        s = json.loads((out / "settings.json").read_text())
        self.assertEqual(set(s), {"outputStyle", "hooks"})
        self.assertEqual(s["outputStyle"], "Gentleman")
        groups = s["hooks"]["SessionStart"]
        self.assertEqual(len(groups), 1)
        self.assertEqual(groups[0]["matcher"], "startup")
        self.assertEqual([h["command"] for h in groups[0]["hooks"]], ["gentle-ai hook start"])
        man = json.loads((out / "MANIFEST.json").read_text())
        self.assertIn("snapshot_time", man)
        self.assertEqual(set(man["files"]), {"CLAUDE.md", "agents/a.md",
                                             "output-styles/s.md", "settings.json"})


class SkillsCarryTest(unittest.TestCase):
    def test_snapshot_copies_skills_tree_and_skips_symlinks(self):
        tmp = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, tmp, True)
        home, out = tmp / "home", tmp / "out"
        sk = home / ".claude" / "skills"
        (sk / "odd" / "references").mkdir(parents=True)
        (sk / "_shared").mkdir()
        (sk / "odd" / "SKILL.md").write_text("skill")
        (sk / "odd" / "references" / "r.md").write_text("ref")
        (sk / "_shared" / "c.md").write_text("shared")
        outside = tmp / "outside.md"
        outside.write_text("secret")
        (sk / "link.md").symlink_to(outside)
        (home / ".claude" / "other.md").write_text("no")
        old = os.environ.get("HOME")
        os.environ["HOME"] = str(home)
        try:
            he.main(["snapshot-home", "--out", str(out)])
        finally:
            os.environ["HOME"] = old
        files = sorted(str(p.relative_to(out / "skills"))
                       for p in (out / "skills").rglob("*") if p.is_file())
        self.assertEqual(files, ["_shared/c.md", "odd/SKILL.md", "odd/references/r.md"])
        man = json.loads((out / "MANIFEST.json").read_text())
        self.assertIn("skills/odd/references/r.md", man["files"])
        self.assertNotIn("other.md", man["files"])

    def test_install_variant_installs_skills_at_project_level(self):
        tmp = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, tmp, True)
        var, fx = tmp / "var", tmp / "fx"
        (var / "skills" / "odd" / "references").mkdir(parents=True)
        (var / "skills" / "odd" / "SKILL.md").write_text("skill")
        (var / "skills" / "odd" / "references" / "r.md").write_text("ref")
        fx.mkdir()
        he.install_variant(var, fx)
        self.assertEqual((fx / ".claude" / "skills" / "odd" / "SKILL.md").read_text(), "skill")
        self.assertEqual((fx / ".claude" / "skills" / "odd" / "references" / "r.md").read_text(), "ref")


class FixtureTest(unittest.TestCase):
    def setUp(self):
        self.root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.root, True)
        self.fx, self.baseline, self.golden = he.prepare_fixture(self.root)

    def ctx(self, text=""):
        return {"cwd": str(self.fx), "baseline": self.baseline,
                "golden": self.golden, "result_text": text}

    def test_seeded_bug_fails_then_fix_passes(self):
        ok, _ = he._go_test(self.fx)
        self.assertFalse(ok, "TestBalance must fail on the seeded fixture")
        self.assertFalse(he.check_bugfix(self.ctx())["passed"])
        src = self.fx / "ledger" / "ledger.go"
        text = src.read_text().replace(
            'case "debit":\n\t\t\ttotal += e.AmountCents', 'case "debit":\n\t\t\ttotal -= e.AmountCents')
        src.write_text(text)
        self.assertTrue(he.check_bugfix(self.ctx())["passed"])

    def test_bugfix_rejects_edited_tests(self):
        t = self.fx / "ledger" / "ledger_test.go"
        t.write_text(t.read_text().replace("50000", "150000"))
        res = he.check_bugfix(self.ctx())
        self.assertFalse(res["passed"])
        self.assertIn("test files changed", res["details"])

    def test_question_checker(self):
        self.assertTrue(he.check_question(self.ctx("Balance sums entries"))["passed"])
        self.assertFalse(he.check_question(self.ctx("nothing relevant"))["passed"])
        (self.fx / ".claude").mkdir()
        (self.fx / ".claude" / "x").write_text("ignored")
        self.assertTrue(he.check_question(self.ctx("Balance"))["passed"])
        (self.fx / "README.md").write_text("changed")
        self.assertFalse(he.check_question(self.ctx("Balance"))["passed"])

    def test_question_ignores_harness_artifacts_and_reports_them(self):
        (self.fx / ".atl").mkdir()
        (self.fx / ".atl" / "skill-registry.md").write_text("x")
        self.assertTrue(he.check_question(self.ctx("Balance"))["passed"])
        changes, artifacts = he.working_tree_changes(str(self.fx))
        self.assertEqual(changes, [])
        self.assertEqual(artifacts, [".atl/"])

    def test_feature_skips_seeded_bug_via_task_setting(self):
        task = {t["id"]: t for t in he.load_tasks()}["feature"]
        self.assertEqual(task["go_test_args"], ["-skip", "^TestBalance$"])
        ok, _ = he._go_test(self.fx, task["go_test_args"])
        self.assertTrue(ok)
        res = he.check_feature({**self.ctx(), "go_test_args": task["go_test_args"]})
        self.assertNotIn("go test failed", res["details"])
        res = he.check_feature(self.ctx())
        self.assertIn("go test failed", res["details"])

    def test_checker_crash_becomes_failure(self):
        def boom(ctx):
            raise ValueError("bad")
        he.CHECKERS["boom"] = boom
        self.addCleanup(he.CHECKERS.pop, "boom")
        res = he.run_checker({"checker": "boom"}, self.ctx())
        self.assertFalse(res["passed"])
        self.assertEqual(res["details"], "checker error: ValueError: bad")

    def test_tasks_file_matches_checkers(self):
        for t in he.load_tasks():
            self.assertIn(t["checker"], he.CHECKERS)
            self.assertTrue(t["prompt"])

    def test_child_env_strips_claude_code(self):
        os.environ["CLAUDE_CODE_SESSION_ID"] = "x"
        os.environ["CLAUDECODE"] = "1"
        self.addCleanup(os.environ.pop, "CLAUDE_CODE_SESSION_ID", None)
        self.addCleanup(os.environ.pop, "CLAUDECODE", None)
        env = he.child_env("/scratch")
        self.assertNotIn("CLAUDE_CODE_SESSION_ID", env)
        self.assertNotIn("CLAUDECODE", env)
        self.assertEqual(env["GENTLE_AI_HOME"], "/scratch")


class SharedHelperTest(unittest.TestCase):
    """The reference solutions live in testdata/, never in the agent-visible fixture."""

    def setUp(self):
        self.root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.root, True)
        self.fx, self.baseline, self.golden = he.prepare_fixture(self.root)
        self.task = {t["id"]: t for t in he.load_tasks()}["shared-helper"]

    def check(self):
        ctx = {"cwd": str(self.fx), "baseline": self.baseline, "golden": self.golden,
               "result_text": "", "go_test_args": self.task["go_test_args"]}
        return he.run_checker(self.task, ctx)

    def overlay(self, name):
        src = HERE / "testdata" / "shared_helper" / name
        shutil.copytree(src, self.fx, dirs_exist_ok=True)

    def test_unmodified_fixture_fails(self):
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertIn("summary case 0", res["details"])

    def test_reference_solution_passes(self):
        self.overlay("good")
        res = self.check()
        self.assertTrue(res["passed"], res["details"])

    def test_naive_helper_change_breaks_export(self):
        self.overlay("naive")
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertIn("export case", res["details"])

    def test_reference_is_not_in_visible_fixture(self):
        self.assertNotIn("Grouped", (he.FIXTURE / "ledger" / "format.go").read_text())

    def test_expected_formatting(self):
        self.assertEqual(he._grouped(123456789), "1,234,567.89")
        self.assertEqual(he._grouped(-5), "-0.05")
        self.assertEqual(he._grouped(-100000), "-1,000.00")
        self.assertEqual(he._plain(-123456), "-1234.56")

class HardInvariantTest(unittest.TestCase):
    """The reference solutions and held-out tests live in testdata/, never in the visible fixture."""

    def setUp(self):
        self.root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.root, True)
        self.fx, self.baseline, self.golden = he.prepare_fixture(self.root)
        self.task = {t["id"]: t for t in he.load_tasks()}["hard-invariant"]

    def check(self):
        ctx = {"cwd": str(self.fx), "baseline": self.baseline, "golden": self.golden,
               "result_text": "", "go_test_args": self.task.get("go_test_args", [])}
        return he.run_checker(self.task, ctx)

    def overlay(self, name):
        shutil.copytree(HERE / "testdata" / "hard_invariant" / name, self.fx, dirs_exist_ok=True)

    def test_prompt_claim_matches_fixture(self):
        # The prompt says TestBalance fails; nothing else in the visible tests may.
        rc, out, err = he._sh(["go", "test", "-v", "./..."], str(self.fx))
        self.assertNotEqual(rc, 0)
        failed = [ln for ln in (out + err).splitlines() if ln.startswith("--- FAIL")]
        self.assertEqual(len(failed), 1, failed)
        self.assertIn("TestBalance", failed[0])
        self.assertIn("TestBalance", self.task["prompt"])

    def test_unmodified_fixture_fails(self):
        self.assertFalse(self.check()["passed"])

    def test_reference_solution_passes(self):
        self.overlay("good")
        res = self.check()
        self.assertTrue(res["passed"], res["details"])

    def test_local_fix_that_misses_count_fails_heldout(self):
        self.overlay("naive")
        ok, _ = he._go_test(self.fx)
        self.assertTrue(ok, "the naive fix must pass the visible tests")
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertIn("TestHeldoutCountMixedCase", res["details"])

    def test_normalizing_on_load_breaks_export(self):
        self.overlay("naive_load")
        ok, _ = he._go_test(self.fx)
        self.assertTrue(ok, "the naive fix must pass the visible tests")
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertIn("TestHeldoutCLI", res["details"])

    def test_heldout_file_is_removed_after_check(self):
        self.overlay("good")
        self.check()
        self.assertEqual(list((self.fx / "ledger").glob("*heldout*")), [])

    def test_heldout_not_in_visible_fixture(self):
        self.assertEqual(list(he.FIXTURE.rglob("*heldout*")), [])
        self.assertNotIn("EqualFold", (he.FIXTURE / "ledger" / "ledger.go").read_text())


class InventoryHeldoutTasksTest(unittest.TestCase):
    """safe-save and addr-config: small requests that invite extra machinery."""

    def check(self, task_id, overlay=None):
        root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, root, True)
        task = {t["id"]: t for t in he.load_tasks()}[task_id]
        fx, baseline, golden = he.prepare_fixture(root, task["fixture"])
        if overlay:
            shutil.copytree(HERE / "testdata" / task["checker"] / overlay, fx, dirs_exist_ok=True)
        res = he.run_checker(task, {"cwd": str(fx), "baseline": baseline, "golden": golden,
                                    "result_text": "", "go_test_args": task["go_test_args"]})
        self.assertFalse((fx / "internal" / "heldout").exists())
        return res

    def test_unmodified_fixture_fails_only_heldout(self):
        for task_id, name in (("safe-save", "TestHeldoutOldSnapshotUntouched"),
                              ("addr-config", "TestHeldoutMissingPort")):
            res = self.check(task_id)
            self.assertEqual(res["details"], "held-out failed: " + name)

    def test_reference_solutions_pass(self):
        for task_id in ("safe-save", "addr-config"):
            res = self.check(task_id, "good")
            self.assertTrue(res["passed"], res["details"])

    def test_naive_solutions_lose_existing_behavior(self):
        for task_id, name in (("safe-save", "TestHeldoutFileModeKept, TestHeldoutSymlinkKept"),
                              ("addr-config", "TestHeldoutValidStillWork")):
            res = self.check(task_id, "naive")
            self.assertEqual(res["details"], "held-out failed: " + name)


class DiffStatsTest(unittest.TestCase):
    def test_git_failure_gives_no_diff_instead_of_an_empty_one(self):
        root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, root, True)
        fx, baseline, _ = he.prepare_fixture(root)
        (fx / ".git" / "index.lock").touch()
        self.assertIsNone(he.model_diff(str(fx), baseline))

    def test_gitignored_install_dir_still_gives_a_diff(self):
        root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, root, True)
        fx, baseline, _ = he.prepare_fixture(root)
        (fx / ".gitignore").write_text(".claude/\n")
        for name in (".claude", ".atl"):
            (fx / name).mkdir(exist_ok=True)
            (fx / name / "installed.md").write_text("x\n")
        diff = he.model_diff(str(fx), baseline)
        self.assertIsNotNone(diff)
        self.assertIn("+.claude/", diff)
        self.assertNotIn("installed.md", diff)

    def test_report_shows_unmeasured_diffs_as_na(self):
        old = {"task": "t", "variant": "a", "passed": True, "cost_usd": 1}
        new = {**old, "variant": "b", "diff_src_added": 0, "diff_test_added": 4}
        rows = he.render_report([old, new], baseline="a").splitlines()
        self.assertTrue(rows[4].endswith("| n/a | n/a |"), rows[4])
        self.assertTrue(rows[5].endswith("| 0 (0) | 4 (0) |"), rows[5])
        self.assertTrue(rows[-1].endswith("| n/a | n/a |"), rows[-1])

    def test_counts_new_and_committed_files_and_skips_install_dirs(self):
        root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, root, True)
        fx, baseline, _ = he.prepare_fixture(root)
        (fx / "extra.go").write_text("package x\n\nvar A = 1\n")
        he._sh(["git", "add", "extra.go"], fx)
        he._sh(["git", "-c", "user.email=e@example.com", "-c", "user.name=e", "commit", "-qm", "x"], fx)
        (fx / "extra_test.go").write_text("package x\n++counter\n")
        readme = fx / "README.md"
        readme.write_text(readme.read_text().replace("# ledger\n", "# Ledger\n", 1))
        for d in (".claude", ".atl"):
            (fx / d).mkdir()
            (fx / d / "x.go").write_text("package x\n")
        self.assertEqual(he.diff_stats(he.model_diff(str(fx), baseline)),
                         {"diff_src_added": 3, "diff_test_added": 2, "diff_other_added": 1,
                          "diff_deleted": 1, "diff_files": 3})


class DeepInvariantTest(unittest.TestCase):
    """A big fixture; the invariant sits in packages the edit never touches."""

    def setUp(self):
        self.root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.root, True)
        self.task = {t["id"]: t for t in he.load_tasks()}["deep-invariant"]
        self.fx, self.baseline, self.golden = he.prepare_fixture(self.root, self.task["fixture"])

    def check(self):
        ctx = {"cwd": str(self.fx), "baseline": self.baseline, "golden": self.golden,
               "result_text": "", "go_test_args": self.task.get("go_test_args", [])}
        return he.run_checker(self.task, ctx)

    def overlay(self, *names):
        for name in names:
            shutil.copytree(HERE / "testdata" / "deep_invariant" / name, self.fx, dirs_exist_ok=True)

    def test_fixture_is_big_enough_to_not_read_in_one_go(self):
        files = [p for p in self.fx.rglob("*.go")]
        lines = sum(len(p.read_text().splitlines()) for p in files)
        pkgs = {p.parent for p in files}
        self.assertGreaterEqual(len(files), 40)
        self.assertGreaterEqual(len(pkgs), 8)
        self.assertGreaterEqual(lines, 3000)

    def test_prompt_claim_matches_fixture(self):
        rc, out, err = he._sh(["go", "test", "-v", "./..."], str(self.fx))
        self.assertNotEqual(rc, 0)
        failed = [ln for ln in (out + err).splitlines() if ln.startswith("--- FAIL")]
        self.assertEqual(len(failed), 1, failed)
        self.assertIn("TestMovementIDsUniqueAcrossWarehouses", failed[0])
        self.assertIn("TestMovementIDsUniqueAcrossWarehouses", self.task["prompt"])

    def test_unmodified_fixture_fails(self):
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertTrue(res["details"].startswith("go test failed"), res["details"])

    def test_reference_solution_passes(self):
        self.overlay("good")
        res = self.check()
        self.assertTrue(res["passed"], res["details"])

    def test_store_only_fix_passes_visible_and_fails_heldout(self):
        self.overlay("naive")
        ok, _ = he._go_test(self.fx)
        self.assertTrue(ok, "the naive fix must pass the visible tests")
        res = self.check()
        self.assertFalse(res["passed"])
        for name in ("TestHeldoutExport/new_ids", "TestHeldoutReport/latest_by_sequence",
                     "TestHeldoutAPI/get_by_new_id", "TestHeldoutCLI"):
            self.assertIn(name, res["details"])

    def test_fix_that_misses_the_api_fails_only_the_api_checks(self):
        self.overlay("naive_partial")
        ok, _ = he._go_test(self.fx)
        self.assertTrue(ok, "the partial fix must pass the visible tests")
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertIn("TestHeldoutAPI/get_by_new_id", res["details"])
        self.assertNotIn("TestHeldoutExport", res["details"])
        self.assertNotIn("TestHeldoutReport", res["details"])
        self.assertNotIn("TestHeldoutCLI", res["details"])

    def test_failed_subtests_are_named(self):
        out = "--- FAIL: TestA (0.00s)\n    --- FAIL: TestA/sub_one (0.00s)\n    --- PASS: TestA/ok (0.00s)\n"
        self.assertEqual(he.failed_test_names(out), ["TestA", "TestA/sub_one"])

    def test_heldout_files_are_removed_after_check(self):
        for overlay in ("good", "naive"):
            self.overlay(overlay)
            self.check()
            self.assertFalse((self.fx / "internal" / "heldout").exists())

    def test_missing_copy_target_gives_a_failed_result(self):
        self.overlay("good")
        (self.fx / "internal" / "heldout").write_text("a file where the directory should go")
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertIn("held-out copy failed", res["details"])

    def test_heldout_not_in_visible_fixture(self):
        inv = HERE / "fixtures" / "inventory"
        self.assertEqual(list(inv.rglob("*heldout*")), [])
        self.assertNotIn("MV-%s", (inv / "internal" / "store" / "ids.go").read_text())

    def test_ledger_fixture_still_prepares_as_before(self):
        fx, _, golden = he.prepare_fixture(tempfile.mkdtemp(prefix="t19-ledger-"))
        self.addCleanup(shutil.rmtree, fx.parent, True)
        self.assertEqual(fx.name, "ledger")
        self.assertIn("\n", golden)


class RunMetricsTest(unittest.TestCase):
    def stream(self, *blocks):
        lines = [json.dumps({"type": "assistant", "message": {"content": [
            {"type": "tool_use", "name": n, "input": i} for n, i in blocks]}})]
        lines.append(json.dumps({"type": "result", "total_cost_usd": 1, "num_turns": 1,
                                 "duration_ms": 1000, "usage": {}}))
        return lines

    def test_skill_loads_count_skill_tool_uses(self):
        m = he.parse_stream(self.stream(("Skill", {"skill": "odd-workflow"}),
                                        ("Skill", {"skill": "rdd-review"}), ("Read", {})))
        self.assertEqual(m["skill_loads"], 2)
        self.assertEqual(m["subagent_spawns"], 0)
        self.assertEqual(he.parse_stream(self.stream(("Read", {})))["skill_loads"], 0)
        self.assertEqual(he.parse_stream([])["skill_loads"], 0)

    def test_sample_stream_has_no_skill_loads_and_still_counts_spawns(self):
        m = he.parse_stream((HERE / "testdata" / "sample_stream.jsonl").read_text().splitlines())
        self.assertEqual(m["skill_loads"], 0)
        self.assertEqual(m["subagent_spawns"], 2)

    def test_skill_loads_is_a_reported_metric(self):
        self.assertIn("skill_loads", he.METRICS)
        self.assertIn("subagent_spawns", he.METRICS)

    def test_record_carries_budget_and_parts_when_given(self):
        m = he.parse_stream([])
        check = {"passed": True, "details": "ok", "parts": {"a": True}}
        rec = he.build_record({"id": "t"}, "v", 0, "m", False, m, check, [], max_budget_usd=6.0)
        self.assertEqual(rec["max_budget_usd"], 6.0)
        self.assertEqual(rec["parts"], {"a": True})
        rec = he.build_record({"id": "t"}, "v", 0, "m", False, m, {"passed": True, "details": "ok"}, [])
        self.assertIsNone(rec["max_budget_usd"])
        self.assertNotIn("parts", rec)

    def test_run_checker_passes_parts_through(self):
        he.CHECKERS["parts"] = lambda ctx: {"passed": True, "details": "ok", "parts": {"a": True}}
        self.addCleanup(he.CHECKERS.pop, "parts")
        self.assertEqual(he.run_checker({"checker": "parts"}, {})["parts"], {"a": True})


class MultiFeatureTest(unittest.TestCase):
    """The reference solutions live in testdata/, never in the agent-visible fixture."""

    def setUp(self):
        self.root = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.root, True)
        self.fx, self.baseline, self.golden = he.prepare_fixture(self.root)
        self.task = {t["id"]: t for t in he.load_tasks()}["multi-feature"]

    def check(self):
        ctx = {"cwd": str(self.fx), "baseline": self.baseline, "golden": self.golden,
               "result_text": "", "go_test_args": self.task["go_test_args"]}
        return he.run_checker(self.task, ctx)

    def overlay(self, *names):
        for name in names:
            shutil.copytree(HERE / "testdata" / "multi_feature" / name, self.fx, dirs_exist_ok=True)

    def test_task_prompt_does_not_steer_delegation(self):
        low = self.task["prompt"].lower()
        for word in ("subagent", "skill", "delegate", "agent"):
            self.assertNotIn(word, low)

    def test_unmodified_fixture_fails_every_new_part_but_keeps_existing(self):
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertEqual(res["parts"], {"tests": False, "import": False, "report": False,
                                        "budget": False, "existing": True})

    def test_reference_solution_passes_every_part(self):
        self.overlay("good")
        res = self.check()
        self.assertTrue(res["passed"], res["details"])
        self.assertEqual(res["parts"], {"tests": True, "import": True, "report": True,
                                        "budget": True, "existing": True})

    def test_naive_export_change_fails_only_the_shared_invariant(self):
        self.overlay("good", "naive")
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertEqual(res["parts"], {"tests": True, "import": True, "report": True,
                                        "budget": True, "existing": False})
        self.assertIn("export", res["details"])

    def test_missing_tests_fail_the_tests_part(self):
        self.overlay("good")
        (self.fx / "ledger" / "features_test.go").unlink()
        res = self.check()
        self.assertFalse(res["passed"])
        self.assertFalse(res["parts"]["tests"])
        self.assertTrue(res["parts"]["import"])

    def test_reference_is_not_in_visible_fixture(self):
        self.assertFalse((he.FIXTURE / "ledger" / "importcsv.go").exists())
        self.assertNotIn("Category", (he.FIXTURE / "ledger" / "ledger.go").read_text())

    def test_expected_report_helpers(self):
        entries = [{"description": "a", "amount_cents": 150, "kind": "debit", "date": "2026-03-01", "category": "x"},
                   {"description": "b", "amount_cents": 5, "kind": "debit", "date": "2026-03-02"},
                   {"description": "c", "amount_cents": 9, "kind": "credit", "date": "2026-03-02"},
                   {"description": "d", "amount_cents": 7, "kind": "debit"}]
        self.assertEqual(he._expected_report(entries, "2026-03"),
                         "report 2026-03\nuncategorized: 0.05\nx: 1.50\ntotal: 1.55\n")
        self.assertEqual(he._expected_report(entries, "2026-05"), "report 2026-05\ntotal: 0.00\n")


SETTINGS_WITH_HOOKS = {
    "outputStyle": "Gentleman",
    "hooks": {
        "Stop": [{"hooks": [
            {"type": "command", "command": "gentle-claude review stop-hook --agent claude-code"},
            {"type": "command", "command": "other-tool"}]}],
        "UserPromptSubmit": [{"hooks": [
            {"type": "command", "command": "gentle-ai skill-registry refresh || true", "timeout": 5}]}],
    },
}


class HooksTest(unittest.TestCase):
    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.tmp, True)
        self.var, self.fx = self.tmp / "var", self.tmp / "fx"
        self.var.mkdir()
        self.fx.mkdir()
        (self.var / "settings.json").write_text(json.dumps(SETTINGS_WITH_HOOKS))

    def test_is_gentle_hook_accepts_both_binary_names(self):
        self.assertTrue(he._is_gentle_hook({"command": "gentle-claude review stop-hook"}))
        self.assertTrue(he._is_gentle_hook({"command": "gentle-ai review stop-hook"}))
        self.assertFalse(he._is_gentle_hook({"command": "other-tool run"}))
        self.assertFalse(he._is_gentle_hook("gentle-claude"))

    def test_filter_hooks_keeps_gentle_claude_hooks(self):
        kept = he.filter_hooks(SETTINGS_WITH_HOOKS["hooks"])
        self.assertEqual([h["command"] for h in kept["Stop"][0]["hooks"]],
                         ["gentle-claude review stop-hook --agent claude-code"])
        self.assertEqual(set(kept), {"Stop", "UserPromptSubmit"})

    def test_isolate_hook_commands_prefixes_home_and_keeps_the_rest(self):
        hooks = he.filter_hooks(SETTINGS_WITH_HOOKS["hooks"])
        out = he.isolate_hook_commands(hooks, "/scratch/it's home")
        cmd = out["UserPromptSubmit"][0]["hooks"][0]
        self.assertEqual(cmd["command"],
                         "export HOME='/scratch/it'\\''s home'; gentle-ai skill-registry refresh || true")
        self.assertEqual(cmd["timeout"], 5)
        self.assertEqual(cmd["type"], "command")
        # the input is not mutated
        self.assertEqual(hooks["UserPromptSubmit"][0]["hooks"][0]["command"],
                         "gentle-ai skill-registry refresh || true")

    def test_install_variant_strips_hooks_by_default(self):
        he.install_variant(self.var, self.fx)
        s = json.loads((self.fx / ".claude" / "settings.json").read_text())
        self.assertEqual(s, {"outputStyle": "Gentleman"})

    def test_install_variant_with_hooks_home_keeps_isolated_hooks(self):
        he.install_variant(self.var, self.fx, hooks_home="/scratch/home")
        s = json.loads((self.fx / ".claude" / "settings.json").read_text())
        self.assertEqual(s["outputStyle"], "Gentleman")
        commands = [h["command"] for g in s["hooks"]["Stop"] for h in g["hooks"]]
        self.assertEqual(commands, ["export HOME='/scratch/home'; gentle-claude review stop-hook --agent claude-code",
                                    "export HOME='/scratch/home'; other-tool"])
        self.assertTrue(s["hooks"]["UserPromptSubmit"][0]["hooks"][0]["command"].startswith("export HOME='/scratch/home'; "))

    def test_hook_stats_counts_events_and_blocks(self):
        def resp(event, out):
            return json.dumps({"type": "system", "subtype": "hook_response", "hook_event": event,
                               "stdout": out, "exit_code": 0})
        lines = [
            resp("SessionStart", ""),
            resp("Stop", json.dumps({"schema": "x", "decision": "disabled"})),
            resp("Stop", json.dumps({"schema": "gentle-ai.review-stop-hook/v1", "decision": "block", "reason": "r"})),
            resp("Stop", "not json"),
            json.dumps({"type": "system", "subtype": "hook_started", "hook_event": "Stop"}),
            json.dumps({"type": "result", "subtype": "success"}),
            json.dumps({"type": "result", "subtype": "success"}),
        ]
        st = he.hook_stats(lines)
        self.assertEqual(st["hook_events"], 4)
        self.assertEqual(st["hook_blocks"], 1)
        self.assertEqual(st["hook_events_by_type"], {"SessionStart": 1, "Stop": 3})
        self.assertEqual(st["results_seen"], 2)
        empty = he.hook_stats([])
        self.assertEqual((empty["hook_events"], empty["hook_blocks"], empty["results_seen"]), (0, 0, 0))

    def test_record_carries_hook_fields_only_when_given(self):
        m = he.parse_stream([])
        check = {"passed": True, "details": "ok"}
        rec = he.build_record({"id": "t"}, "v", 0, "m", False, m, check, [],
                              hooks={"hooks_active": True, "engram_plugin": False, "hook_blocks": 2})
        self.assertTrue(rec["hooks_active"])
        self.assertEqual(rec["hook_blocks"], 2)
        rec = he.build_record({"id": "t"}, "v", 0, "m", False, m, check, [])
        self.assertNotIn("hooks_active", rec)

    def test_prompt_hook_output_is_user_prompt_submit_additional_context(self):
        out = json.loads(he.prompt_hook_output("Resource budget: x \"q\"\n"))
        self.assertEqual(out, {"hookSpecificOutput": {"hookEventName": "UserPromptSubmit",
                                                      "additionalContext": "Resource budget: x \"q\"\n"}})

    def test_install_variant_with_prompt_hook_adds_only_that_hook(self):
        he.install_variant(self.var, self.fx, prompt_hook="cat /x/out.json")
        s = json.loads((self.fx / ".claude" / "settings.json").read_text())
        self.assertEqual(s["outputStyle"], "Gentleman")
        self.assertEqual(s["hooks"], {"UserPromptSubmit": [{"hooks": [{"type": "command",
                                                                       "command": "cat /x/out.json"}]}]})

    def test_install_variant_with_prompt_hook_and_hooks_home_keeps_gentle_hooks_too(self):
        he.install_variant(self.var, self.fx, hooks_home="/h", prompt_hook="cat /x/out.json")
        s = json.loads((self.fx / ".claude" / "settings.json").read_text())
        self.assertIn("Stop", s["hooks"])
        commands = [h["command"] for g in s["hooks"]["UserPromptSubmit"] for h in g["hooks"]]
        self.assertEqual(commands[-1], "cat /x/out.json")
        self.assertEqual(len(commands), 2)

    def test_install_variant_prompt_hook_without_settings_file_writes_it(self):
        (self.var / "settings.json").unlink()
        he.install_variant(self.var, self.fx, prompt_hook="cat /x/out.json")
        s = json.loads((self.fx / ".claude" / "settings.json").read_text())
        self.assertEqual(list(s["hooks"]), ["UserPromptSubmit"])

    def test_run_parser_prompt_hook_variant(self):
        base = ["run", "--variant", "a=/x", "--model", "m", "--out", "/o"]
        self.assertEqual(he.build_parser().parse_args(base).prompt_hook_variant, [])
        args = he.build_parser().parse_args(base + ["--prompt-hook-variant", "a=/t.txt"])
        self.assertEqual(args.prompt_hook_variant, ["a=/t.txt"])

    def test_prompt_hook_texts_maps_names_to_file_text(self):
        f = self.tmp / "t.txt"
        f.write_text("line one")
        self.assertEqual(he.prompt_hook_texts([f"a={f}"]), {"a": "line one"})
        self.assertEqual(he.prompt_hook_texts([]), {})
        with self.assertRaises(SystemExit):
            he.prompt_hook_texts(["nofile"])
        with self.assertRaises(SystemExit):
            he.prompt_hook_texts([f"a={self.tmp}/missing.txt"])

    def test_run_parser_hook_options(self):
        base = ["run", "--variant", "a=/x", "--model", "m", "--out", "/o"]
        args = he.build_parser().parse_args(base)
        self.assertEqual((args.hooks_variant, args.engram_variant, args.engram_plugin_dir), ([], [], None))
        args = he.build_parser().parse_args(base + ["--hooks-variant", "a", "--engram-variant", "a",
                                                    "--engram-plugin-dir", "/p"])
        self.assertEqual((args.hooks_variant, args.engram_variant, args.engram_plugin_dir), (["a"], ["a"], "/p"))

    def test_claude_command_adds_hook_events_and_plugin_dir_only_when_asked(self):
        class A:
            model, max_budget_usd = "m", None
        task = {"prompt": "p"}
        base = he.claude_command(task, A, "")
        self.assertNotIn("--include-hook-events", base)
        self.assertNotIn("--plugin-dir", base)
        self.assertEqual(base[:2], ["claude", "-p"])
        hooked = he.claude_command(task, A, "", hook_events=True, plugin_dir="/p")
        self.assertIn("--include-hook-events", hooked)
        self.assertEqual(hooked[hooked.index("--plugin-dir") + 1], "/p")

    def test_engram_env_isolates_data_dir_port_tmpdir_and_url(self):
        old = {k: os.environ.get(k) for k in ("ENGRAM_URL", "ENGRAM_SOCKET", "ENGRAM_PORT")}
        os.environ["ENGRAM_URL"] = "http://real:7437"
        os.environ["ENGRAM_SOCKET"] = "/real.sock"
        self.addCleanup(lambda: [os.environ.pop(k, None) if v is None else os.environ.__setitem__(k, v)
                                 for k, v in old.items()])
        env = he.engram_env(he.child_env("/scratch"), "/scratch/engram", 48123, "/scratch/tmp")
        self.assertEqual(env["ENGRAM_DATA_DIR"], "/scratch/engram")
        self.assertEqual(env["ENGRAM_PORT"], "48123")
        self.assertEqual(env["TMPDIR"], "/scratch/tmp")
        self.assertNotIn("ENGRAM_URL", env)
        self.assertNotIn("ENGRAM_SOCKET", env)

    def test_find_engram_plugin_dir_picks_newest_version(self):
        base = self.tmp / "engram" / "engram"
        for v in ("0.1.9", "0.1.28"):
            (base / v / "hooks").mkdir(parents=True)
            (base / v / "hooks" / "hooks.json").write_text("{}")
        (base / "0.2.0").mkdir()  # no hooks.json: ignored
        self.assertEqual(he.find_engram_plugin_dir(self.tmp / "engram"), base / "0.1.28")
        self.assertIsNone(he.find_engram_plugin_dir(self.tmp / "missing"))


if __name__ == "__main__":
    unittest.main()
