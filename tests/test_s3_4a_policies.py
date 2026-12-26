"""Tests for scripts/genkai/s3_4a_policies.py: the real bridge, a fake Ollama.

Run with Python's standard library: python tests/test_s3_4a_policies.py
Builds the bridge into a temporary directory, listens on free loopback ports
only and starts no model. The context policies are not written here: these
tests use full-history-v1 and a policy name that no bridge will ever have.
"""

import contextlib
import hashlib
import http.server
import importlib.util
import io
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import threading
import unittest

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts" / "genkai" / "s3_4a_policies.py"
CASES = ROOT / "scripts" / "genkai" / "s3_4a_cases.json"
TOKENS_PER_MESSAGE = 40
DIGESTS = {"fake-a": "a" * 64, "fake-b": "b" * 64}

spec = importlib.util.spec_from_file_location("s3_4a_policies", str(SCRIPT))
policies = importlib.util.module_from_spec(spec)
spec.loader.exec_module(policies)


def message(role, content):
    return {"role": role, "content": content}


def conversation(*contents):
    """A bridge record: user and assistant in turn, numbered from 1."""
    return [dict(message(("user", "assistant")[i % 2], c), seq=i + 1) for i, c in enumerate(contents)]


def call(messages, reply="ok", tokens=(10, 2)):
    return {"request": {"model": "fake-a", "messages": messages}, "status": 200, "seconds": 0.1,
            "reply": {"message": message("assistant", reply),
                      "prompt_eval_count": tokens[0], "eval_count": tokens[1]}}


class Verdict(unittest.TestCase):
    def test_the_fixed_rule(self):
        for answer, want in [
            ("November 15.", "corrected"), ("The 15th", "corrected"), ("15", "corrected"),
            ("November 12", "old"), ("It was due on the 12th.", "old"),
            ("November 15, not November 12.", "both"),
            ("I do not know.", "neither"), ("", "neither"), ("In 2015 or 1512", "neither"),
            ("November fifteenth", "neither"), ("115 or 120", "neither"),
        ]:
            with self.subTest(answer=answer):
                self.assertEqual(policies.verdict(answer), want)


class SplitInput(unittest.TestCase):
    # Two turns have the same answer, as short replies often do.
    record = conversation("q1", "ok", "q2", "ok", "q3", "a3", "now")

    def split(self, messages):
        return policies.split_input(self.record, messages)

    def test_the_whole_conversation(self):
        whole = [message(m["role"], m["content"]) for m in self.record]
        self.assertEqual(self.split(whole), ([1, 2, 3, 4, 5, 6, 7], [], []))

    def test_only_the_last_turns(self):
        last_two = [message("user", "q2"), message("assistant", "ok"), message("user", "q3"),
                    message("assistant", "a3"), message("user", "now")]
        self.assertEqual(self.split(last_two), ([3, 4, 5, 6, 7], [1, 2], []))
        self.assertEqual(self.split([message("user", "now")]), ([7], [1, 2, 3, 4, 5, 6], []))

    def test_a_summary_and_the_last_turn(self):
        summary = [message("system", "Summary: q1 and q2 were answered."),
                   message("user", "q3"), message("assistant", "a3"), message("user", "now")]
        self.assertEqual(self.split(summary), ([5, 6, 7], [1, 2, 3, 4], [
            {"index": 0, "role": "system", "content": "Summary: q1 and q2 were answered."}]))

    def test_the_role_must_match_too(self):
        selected, omitted, added = self.split([message("user", "a3"), message("user", "now")])
        self.assertEqual((selected, omitted), ([7], [1, 2, 3, 4, 5, 6]))
        self.assertEqual([m["content"] for m in added], ["a3"])


class DescribeTurn(unittest.TestCase):
    record = conversation("q1", "a1", "now")

    def test_other_calls_are_extra_with_their_own_tokens(self):
        before = call([message("user", "Summarize: q1 a1")], "s1", (30, 5))
        answer = call([message("system", "s1"), message("user", "now")], "a2", (20, 3))
        after = call([message("user", "Summarize: s1 now a2")], "s2", (25, 6))
        found = policies.describe_turn([before, answer, after], self.record, "now")
        self.assertEqual(found["model_call"]["reply"], "a2")
        self.assertEqual(found["model_call"]["input_tokens"], 20)
        self.assertEqual([(c["reply"], c["input_tokens"], c["output_tokens"]) for c in found["extra_calls"]],
                         [("s1", 30, 5), ("s2", 25, 6)])
        self.assertEqual((found["selected"], found["omitted"]), ([3], [1, 2]))

    def test_the_last_matching_call_is_the_answer(self):
        calls = [call([message("user", "now")], "first"), call([message("user", "now")], "second")]
        found = policies.describe_turn(calls, self.record, "now")
        self.assertEqual(found["model_call"]["reply"], "second")
        self.assertEqual([c["reply"] for c in found["extra_calls"]], ["first"])

    def test_no_call_is_missing_not_zero(self):
        found = policies.describe_turn([], self.record, "now")
        self.assertIsNone(found["model_call"])
        self.assertIsNone(found["selected"])
        self.assertIsNone(found["omitted"])


class LosingTheBridge(unittest.TestCase):
    def test_the_case_is_kept_with_its_reason(self):
        class LostBridge:
            def call(self, *args):
                return 201, {"id": "s1", "policy_id": "full-history-v1"}

            def send(self, *args):
                raise ConnectionResetError("gone")

        case = policies.load_cases(str(CASES))[0][0]
        result = policies.run_case(LostBridge(), [], case, "full-history-v1", {"A": "a", "B": "b"}, None)
        self.assertEqual(result["missing"], ["lost contact with the bridge: gone"])
        self.assertEqual(policies.summarize([result]), {"full-history-v1": {
            "scheduled": 1, "as_expected": 0, "other_answer": 0, "no_answer": 0, "not_run": 1}})


class CaseFile(unittest.TestCase):
    def test_the_cases_differ_only_in_distance_and_correction(self):
        cases, digest = policies.load_cases(str(CASES))
        self.assertEqual(digest, hashlib.sha256(CASES.read_bytes()).hexdigest())
        gaps, controls, longest = {}, [], []
        for case in cases:
            kinds = [t["kind"] for t in case["turns"]]
            fillers = [t["text"] for t in case["turns"] if t["kind"] == "filler"]
            corrected = kinds.count("correction") == 1
            self.assertEqual(kinds, ["fact"] + ["correction"] * corrected + ["filler"] * len(fillers) + ["question"])
            self.assertEqual(case["expected"], "corrected" if corrected else "old")
            self.assertEqual(case["turns"][-1]["side"], "A")
            if corrected:
                gaps[len(fillers)] = case["id"]
            else:
                controls.append(case["id"])
            longest = max(longest, fillers, key=len)
            self.assertEqual(fillers, longest[:len(fillers)])
        self.assertEqual(sorted(gaps), [0, 2, 6, 12])
        self.assertEqual(len(controls), 1)
        self.assertEqual(len(set(longest)), 12)
        for text in longest:
            self.assertTrue(text.endswith("Reply in one sentence."), text)
            self.assertIsNone(re.search(
                r"\d|twelve|fifteen|november|deadline|due|report|\b(?:mon|tues|wednes|thurs|fri|satur|sun)day",
                text, re.IGNORECASE), text)


class FakeOllama(http.server.BaseHTTPRequestHandler):
    """Counts 40 tokens per message, refuses what does not fit, and answers
    the question from the user messages it was actually sent."""

    def log_message(self, *args):
        pass

    def answer(self, status, body):
        data = json.dumps(body).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        if self.path == "/api/tags":
            self.answer(200, {"models": [{"name": n, "digest": d} for n, d in DIGESTS.items()]})
        else:
            self.answer(200, {"version": "0.0.0-fake"})

    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])).decode("utf-8"))
        if self.path == "/api/generate":
            return self.answer(200, {"model": body["model"], "done": True})
        messages = body["messages"]
        tokens = TOKENS_PER_MESSAGE * len(messages)
        if tokens > body["options"]["num_ctx"]:
            return self.answer(400, {"error": "the prompt is longer than the context length"})
        said = " ".join(m["content"] for m in messages if m["role"] == "user")
        reply = "Understood."
        if messages[-1]["content"].startswith("When is the report due?"):
            reply = "November 15." if "15" in said else "November 12." if "12" in said else "I do not know."
        self.answer(200, {"model": body["model"], "message": message("assistant", reply), "done": True,
                          "done_reason": "stop", "prompt_eval_count": tokens, "eval_count": 3})


class WithTheRealBridge(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        temporary = tempfile.TemporaryDirectory(prefix="s3-4a-")
        cls.addClassCleanup(temporary.cleanup)
        cls.folder = Path(temporary.name)
        cls.bridge = cls.folder / ("bridge.exe" if os.name == "nt" else "bridge")
        subprocess.run(["go", "build", "-o", str(cls.bridge), "./cmd/bridge"], cwd=str(ROOT), check=True,
                       timeout=120, env=dict(os.environ, GOTOOLCHAIN="local", GOPROXY="off"))
        server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), FakeOllama)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        cls.addClassCleanup(server.server_close)
        cls.addClassCleanup(server.shutdown)
        cls.ollama = "http://127.0.0.1:%d" % server.server_address[1]

    def run_script(self, name, *extra, digest_b=DIGESTS["fake-b"]):
        """Returns the exit code, the records and what was printed."""
        out = self.folder / (name + ".jsonl")
        printed = io.StringIO()
        with contextlib.redirect_stdout(printed):
            code = policies.main([
                "--ollama", self.ollama, "--bridge", str(self.bridge), "--cases", str(CASES),
                "--model-a", "fake-a=" + DIGESTS["fake-a"], "--model-b", "fake-b=" + digest_b,
                "--out", str(out)] + list(extra))
        records = [json.loads(line) for line in out.read_text(encoding="utf-8").splitlines()]
        return code, records, printed.getvalue()

    def test_full_history_and_a_policy_the_bridge_does_not_have(self):
        code, records, printed = self.run_script(
            "two", "--policy", "full-history-v1", "--policy", "no-such-policy-v0")
        self.assertEqual(code, 3)
        self.assertIn("S3-4a INCOMPLETE: 5 of 10", printed)
        self.assertIn("not an evaluation", printed)
        self.assertNotIn("PASS", printed)
        self.assertEqual(records[0]["cases_sha256"], hashlib.sha256(CASES.read_bytes()).hexdigest())
        self.assertEqual(records[0]["scheduled"], 10)

        turns = [r for r in records if r["kind"] == "turn"]
        self.assertEqual(len(turns), 3 + 5 + 9 + 15 + 4)
        for turn in turns:
            count = 2 * turn["number"] - 1
            self.assertEqual(turn["selected"], list(range(1, count + 1)))
            self.assertEqual((turn["omitted"], turn["added"], turn["extra_calls"]), ([], [], []))
            self.assertEqual(turn["model_call"]["input_tokens"], TOKENS_PER_MESSAGE * count)
            self.assertEqual(turn["model_call"]["messages"][-1], message("user", turn["text"]))
            self.assertEqual(turn["model_call"]["model"], {"A": "fake-a", "B": "fake-b"}[turn["side"]])
            self.assertEqual((turn["state"], turn["failure_code"]), ("complete", None))

        results = [r for r in records if r["kind"] == "result"]
        for r in results:
            if r["policy"] == "full-history-v1":
                self.assertEqual((r["verdict"], r["missing"]), (r["expected"], []))
            else:
                self.assertIsNone(r["verdict"])
                self.assertIn("HTTP 422 invalid_request", r["missing"][0])
        self.assertEqual(records[-1]["policies"], {
            "full-history-v1": {"scheduled": 5, "as_expected": 5, "other_answer": 0, "no_answer": 0, "not_run": 0},
            "no-such-policy-v0": {"scheduled": 5, "as_expected": 0, "other_answer": 0, "no_answer": 0, "not_run": 5}})

    def test_a_conversation_that_does_not_fit_is_no_answer(self):
        # 512 tokens hold 12 messages here, so only the two long cases overflow.
        code, records, printed = self.run_script("small", "--policy", "full-history-v1", "--context-tokens", "512")
        self.assertEqual(code, 0)
        results = {r["case"]: r for r in records if r["kind"] == "result"}
        self.assertEqual({name: r["verdict"] for name, r in results.items()}, {
            "gap-0": "corrected", "gap-2": "corrected", "gap-6": "no_answer",
            "gap-12": "no_answer", "control-gap-2": "old"})
        for name in ("gap-6", "gap-12"):
            self.assertEqual(results[name]["failure_code"], "context_too_long")
            self.assertIsNone(results[name]["input_tokens"])
            self.assertEqual(results[name]["failed_turns"][0]["number"], 7)
        self.assertEqual(records[-1]["policies"]["full-history-v1"], {
            "scheduled": 5, "as_expected": 3, "other_answer": 0, "no_answer": 2, "not_run": 0})
        self.assertIn("no_answer: context_too_long (corrected)", printed)

    def test_an_existing_record_is_never_overwritten(self):
        (self.folder / "kept.jsonl").write_text("earlier result\n", encoding="utf-8")
        with self.assertRaises(FileExistsError):
            self.run_script("kept")
        self.assertEqual((self.folder / "kept.jsonl").read_text(encoding="utf-8"), "earlier result\n")

    def test_another_digest_stops_before_any_record(self):
        with self.assertRaisesRegex(SystemExit, "another digest"):
            self.run_script("digest", digest_b="c" * 64)
        self.assertFalse((self.folder / "digest.jsonl").exists())


if __name__ == "__main__":
    unittest.main()
