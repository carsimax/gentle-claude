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


if __name__ == "__main__":
    unittest.main()
