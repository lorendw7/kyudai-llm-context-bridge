"""Tests for scripts/genkai/large_smoke.py against a fake Ollama on loopback.

Standard library only: python tests/test_large_smoke.py
Time is a fake clock that only the fake server moves, so nothing waits.
"""

import contextlib
import http.server
import importlib.util
import io
import json
from pathlib import Path
import re
import sys
import threading
import unittest
from unittest import mock

SCRIPTS = Path(__file__).resolve().parents[1] / "scripts" / "genkai"
sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location("large_smoke", SCRIPTS / "large_smoke.py")
large_smoke = importlib.util.module_from_spec(spec)
spec.loader.exec_module(large_smoke)

GPT, QWEN = "gpt-oss:120b", "qwen3.5:122b"
DIGESTS = {GPT: "a" * 64, QWEN: "b" * 64}
GIB = 1 << 30
TOKENS_PER_LINE = 21


class FakeOllama:
    """Enough of the API for the script. Loading moves the clock, not the wall."""

    def __init__(self):
        self.now = 0.0
        self.load_seconds = 10
        self.size = 70 * GIB
        self.vram = {}      # context -> size_vram; default: all of it
        self.answers = {}   # model -> (status, body) for the deadline conversation
        self.refuse_load = {}  # (model, context) -> (status, body)
        self.loaded = None
        self.loads, self.unloads, self.chats = [], [], []
        fake = self

        class Handler(http.server.BaseHTTPRequestHandler):
            def log_message(self, *args):
                pass

            def reply(self, status, body):
                data = json.dumps(body).encode("utf-8")
                self.send_response(status)
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            def do_GET(self):
                self.reply(200, fake.get(self.path))

            def do_POST(self):
                body = json.loads(self.rfile.read(int(self.headers["Content-Length"])).decode("utf-8"))
                self.reply(*fake.post(self.path, body))

        self.server = http.server.HTTPServer(("127.0.0.1", 0), Handler)
        self.url = "http://127.0.0.1:%d" % self.server.server_address[1]
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def close(self):
        self.server.shutdown()
        self.server.server_close()

    def get(self, path):
        if path == "/api/tags":
            return {"models": [{"name": n, "digest": d} for n, d in DIGESTS.items()]}
        if path == "/api/version":
            return {"version": "0.40.25"}
        if self.loaded is None:
            return {"models": []}
        model, context = self.loaded
        return {"models": [{"name": model, "size": self.size, "context_length": context,
                            "size_vram": self.vram.get(context, self.size)}]}

    def post(self, path, body):
        if path == "/api/generate":
            assert body["keep_alive"] == 0
            self.unloads.append(body["model"])
            self.loaded = None
            return 200, {"done": True, "done_reason": "unload"}
        self.chats.append(body)
        key = (body["model"], body["options"]["num_ctx"])
        load_duration = 1000000
        if self.loaded != key:
            if key in self.refuse_load:
                return self.refuse_load[key]
            self.loads.append(key)
            self.loaded = key
            self.now += self.load_seconds
            load_duration = int(self.load_seconds * 1e9)
        if body["messages"] == large_smoke.DEADLINE and body["model"] in self.answers:
            return self.answers[body["model"]]
        read = 12 + TOKENS_PER_LINE * (body["messages"][-1]["content"].count("\n") + 1)
        if read > key[1]:
            return 400, {"error": "the prompt is longer than the context length"}
        return 200, answer("November 15", prompt_eval_count=read, load_duration=load_duration,
                           prompt_eval_cached_count=12)


def answer(content, thinking=None, **fields):
    message = {"role": "assistant", "content": content}
    if thinking:
        message["thinking"] = thinking
    reply = {"message": message, "done": True, "done_reason": "stop", "prompt_eval_count": 90,
             "prompt_eval_duration": 2000000000, "eval_count": 100, "eval_duration": 4000000000}
    reply.update(fields)
    return reply


class LargeSmokeTest(unittest.TestCase):
    def setUp(self):
        self.fake = FakeOllama()
        self.addCleanup(self.fake.close)
        self.patch("clock", lambda: self.fake.now)
        self.patch("POLL_SECONDS", 0)
        self.patch("gpu_memory", lambda: [{"index": 0, "used_mib": 72000, "total_mib": 95830}])

    def patch(self, name, value):
        self.addCleanup(setattr, large_smoke, name, getattr(large_smoke, name))
        setattr(large_smoke, name, value)

    def run_smoke(self, contexts=(8192, 131072, 32768), budget=1620, digests=DIGESTS):
        arguments = ["--ollama", self.fake.url, "--budget", str(budget)]
        for context in contexts:
            arguments += ["--context", str(context)]
        for name, digest in digests.items():
            arguments += ["--model", "%s=%s" % (name, digest)]
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            code = large_smoke.main(arguments)
        self.text = out.getvalue()
        self.records = [json.loads(line) for line in self.text.splitlines() if line.startswith("{")]
        return code

    def of(self, kind, **fields):
        return [r for r in self.records
                if r["kind"] == kind and all(r[name] == value for name, value in fields.items())]

    def test_everything_measured_one_model_at_a_time(self):
        self.assertEqual(self.run_smoke(), 0)
        order = [(m, c) for c in (8192, 131072, 32768) for m in (GPT, QWEN)]
        self.assertEqual(self.fake.loads, order)
        self.assertEqual(self.fake.unloads, [m for m, _ in order])
        for model, context in order:
            self.assertEqual(self.of("load", model=model, context=context)[0]["load_seconds"], 10)
            placement = self.of("placement", model=model, context=context)[0]
            self.assertIs(placement["fully_on_gpu"], True)
            self.assertIs(placement["nvidia_smi_agrees"], True)
            speed = self.of("speed", model=model, context=context)[0]
            self.assertEqual(speed["output_tokens_per_second"], 25.0)
            self.assertEqual(speed["prompt_tokens_per_second"], (speed["prompt_tokens"] - 12) / 2)
            # The prompt nearly fills the context, and leaves room for the answer.
            self.assertGreater(speed["prompt_tokens"], 0.7 * context)
            self.assertLess(speed["prompt_tokens"], context - large_smoke.SPEED_OUTPUT)
        self.assertGreater(self.of("speed", model=GPT, context=131072)[0]["prompt_tokens"], 110000)
        self.assertIn("large-model smoke PASS", self.text)

    def test_sends_exactly_the_bridges_request(self):
        self.run_smoke(contexts=[8192])
        sent = [b for b in self.fake.chats if b["messages"] == large_smoke.DEADLINE]
        self.assertEqual([b["model"] for b in sent], [GPT, QWEN])
        self.assertEqual(sent[0], {"model": GPT, "messages": large_smoke.DEADLINE, "stream": False, "think": False,
                                   "truncate": False, "shift": False, "options": {"num_ctx": 8192}})

    def test_wrong_digest_stops_before_loading(self):
        with self.assertRaises(SystemExit) as stopped:
            self.run_smoke(digests={GPT: DIGESTS[GPT], QWEN: "c" * 64})
        self.assertIn("ERROR: qwen3.5:122b is missing or has another digest", str(stopped.exception))
        self.assertEqual((self.fake.chats, self.fake.loads), ([], []))

    def test_missing_model_stops_before_loading(self):
        with self.assertRaises(SystemExit):
            self.run_smoke(digests={"other:1b": "a" * 64})
        self.assertEqual(self.fake.chats, [])

    def test_partial_placement_is_reported_and_is_not_a_failure(self):
        self.fake.vram[131072] = 60 * GIB
        self.assertEqual(self.run_smoke(), 0)
        self.assertEqual([r["fully_on_gpu"] for r in self.of("placement", model=QWEN)], [True, False, True])
        self.assertEqual(self.of("placement", model=QWEN, context=131072)[0]["size_vram_bytes"], 60 * GIB)
        self.assertIn("qwen3.5:122b at 131072: PARTLY ON THE CPU", self.text)

    def test_nvidia_smi_disagreeing_is_pointed_out(self):
        self.patch("gpu_memory", lambda: [{"index": 0, "used_mib": 900, "total_mib": 95830}])
        self.run_smoke(contexts=[8192])
        self.assertIs(self.of("placement", model=GPT)[0]["nvidia_smi_agrees"], False)
        self.assertIn("LESS THAN OLLAMA REPORTS", self.text)

    def test_time_budget_skips_later_contexts_and_says_why(self):
        self.fake.load_seconds = 600
        self.assertEqual(self.run_smoke(budget=1810), 0)
        self.assertEqual(self.fake.loads, [(GPT, 8192), (QWEN, 8192), (GPT, 131072)])
        self.assertTrue(self.of("load", model=GPT, context=8192)[0]["longer_than_bridge_timeout"])
        for model, context, what in ((GPT, 131072, "requests"), (QWEN, 131072, "everything"),
                                     (GPT, 32768, "everything"), (QWEN, 32768, "everything")):
            gap = self.of("not_measured", model=model, context=context)[0]
            self.assertEqual((gap["what"], gap["because_of_time"]), (what, True))
            self.assertEqual(gap["reason"], "10 s of the time budget left, 30 needed")
        self.assertEqual(len(self.of("placement")), 3)  # what was measured is kept

    def test_no_time_for_the_second_model_is_a_failure(self):
        self.fake.load_seconds = 600
        self.assertEqual(self.run_smoke(budget=610), 1)
        self.assertIn("PROBLEM qwen3.5:122b at 8192: everything", self.text)

    def test_refused_request_is_recorded_with_its_status(self):
        self.fake.answers[GPT] = (400, {"error": "invalid think value"})
        self.assertEqual(self.run_smoke(contexts=[8192]), 0)
        refused = self.of("bridge_request", model=GPT)[0]
        self.assertEqual((refused["status"], refused["error"]), (400, "invalid think value"))
        self.assertEqual(refused["bridge_outcome"], "failed: HTTP 400")
        self.assertEqual(self.of("bridge_request", model=QWEN)[0]["bridge_outcome"], "complete")

    def test_reasoning_and_empty_answers_are_visible(self):
        self.fake.answers[GPT] = (200, answer("November 15", thinking="The user corrected it.", eval_count=40))
        self.fake.answers[QWEN] = (200, answer("", thinking="Hmm.", done_reason="length"))
        self.assertEqual(self.run_smoke(contexts=[8192]), 0)
        first, second = self.of("bridge_request")
        self.assertEqual((first["thinking"], first["output_tokens"]), ("The user corrected it.", 40))
        self.assertEqual((first["bridge_outcome"], first["names_the_15th"]), ("complete", True))
        self.assertEqual((second["bridge_outcome"], second["names_the_15th"]), ("failed: empty answer", False))

    def test_refused_load_fails_but_the_rest_is_measured(self):
        self.fake.refuse_load[GPT, 8192] = (500, {"error": "llama-server process has terminated"})
        self.assertEqual(self.run_smoke(contexts=[8192]), 1)
        self.assertEqual(self.of("load", model=GPT)[0]["status"], 500)
        self.assertIn("PROBLEM gpt-oss:120b at 8192: load: HTTP 500: llama-server process has terminated", self.text)
        self.assertEqual(len(self.of("speed", model=QWEN)), 1)

    def test_no_answer_at_all_is_a_failure(self):
        status, reply = large_smoke.call("http://127.0.0.1:1/api/tags", timeout=5)
        self.assertIsNone(status)
        self.assertTrue(reply["error"])


class GpuMemoryTest(unittest.TestCase):
    def read(self, run):
        with mock.patch.object(large_smoke.subprocess, "run", run):
            return large_smoke.gpu_memory()

    def test_reads_every_gpu(self):
        done = mock.Mock(stdout=b"0, 40569, 95830\n1, 4, 95830\n")
        self.assertEqual(self.read(mock.Mock(return_value=done)), [
            {"index": 0, "used_mib": 40569, "total_mib": 95830}, {"index": 1, "used_mib": 4, "total_mib": 95830}])

    def test_says_why_when_there_is_no_answer(self):
        self.assertEqual(self.read(mock.Mock(side_effect=FileNotFoundError())), {"error": "FileNotFoundError"})
        done = mock.Mock(stdout=b"0, [N/A], 95830\n")
        self.assertEqual(self.read(mock.Mock(return_value=done)), {"error": "unexpected nvidia-smi output"})


class JobScriptTest(unittest.TestCase):
    def test_digests_are_the_ones_fetch_large_downloads(self):
        fetched = dict(("%s:%s" % (name, tag), digest) for name, tag, digest in re.findall(
            r'"(\S+) (\S+) ([0-9a-f]{64})"', (SCRIPTS / "fetch_large.sh").read_text(encoding="utf-8")))
        used = dict(re.findall(r'--model "(\S+)=([0-9a-f]{64})"',
                               (SCRIPTS / "large_smoke.sh").read_text(encoding="utf-8")))
        self.assertEqual(used, fetched)
        self.assertEqual(sorted(used), [GPT, QWEN])


if __name__ == "__main__":
    unittest.main()
