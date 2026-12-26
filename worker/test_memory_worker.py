"""S3-1 worker tests, over real loopback HTTP with synthetic data.

    python -m unittest discover -s worker
"""

import http.client
import json
import os
import pathlib
import subprocess
import sys
import threading
import time
import unittest

import memory_worker as worker

ROOT = pathlib.Path(__file__).resolve().parent.parent
CONTRACT = json.loads((ROOT / "contracts" / "memory-v1.json").read_text(encoding="utf-8"))
TOKEN = CONTRACT["token"]
SCOPE = {"lab_id": "lab-a", "user_id": "user-1", "session_id": "s1"}


def ingest_body(operation_id="op-1", content="The deadline is November 15."):
    return {"schema_version": "1", "scope": SCOPE, "operation_id": operation_id,
            "messages": [{"id": "user1", "role": "user", "content": content}]}


LIST_BODY = {"schema_version": "1", "scope": SCOPE}


class WorkerCase(unittest.TestCase):
    store_class = worker.InMemoryStore

    def setUp(self):
        self.store = self.store_class()
        self.server = worker.MemoryServer(("127.0.0.1", 0), TOKEN, self.store)
        thread = threading.Thread(target=self.server.serve_forever, kwargs={"poll_interval": 0.01})
        thread.start()
        self.addCleanup(self.server.server_close)
        self.addCleanup(thread.join)
        self.addCleanup(self.server.shutdown)

    def raw(self, method, path, body=None, headers=None):
        connection = http.client.HTTPConnection(*self.server.server_address, timeout=5)
        try:
            connection.request(method, path, body=body, headers=headers or {})
            response = connection.getresponse()
            self.assertEqual(response.headers["Content-Type"], "application/json")
            return response.status, json.loads(response.read())
        finally:
            connection.close()

    def post(self, operation, body, token=TOKEN):
        data = body if isinstance(body, bytes) else json.dumps(body).encode()
        return self.raw("POST", "/v1/" + operation, data, {"Authorization": "Bearer " + token})


class ContractTest(WorkerCase):
    def test_every_step_of_the_shared_contract(self):
        for step in CONTRACT["steps"]:
            with self.subTest(step["name"]):
                got = self.post(step["operation"], step["request"], step.get("token", TOKEN))
                self.assertEqual(got, (step["status"], step["response"]))


class HTTPTest(WorkerCase):
    def test_health_is_public_and_says_nothing_else(self):
        self.assertEqual(self.raw("GET", "/health"), (200, {"status": "ok", "service": "memory-worker"}))

    def test_a_second_worker_cannot_share_the_port(self):
        with self.assertRaises(OSError):
            worker.MemoryServer(self.server.server_address, TOKEN, self.store_class()).server_close()

    def test_every_operation_requires_the_secret(self):
        for operation in ("ingest", "search", "list", "delete", "unknown"):
            for headers in ({}, {"Authorization": TOKEN}, {"Authorization": "Bearer "},
                            {"Authorization": "Bearer " + TOKEN + "x"}, {"Authorization": "Bearer \xe9"}):
                with self.subTest(operation=operation, headers=headers):
                    self.assertEqual(self.raw("POST", "/v1/" + operation, b"{}", headers),
                                     (401, {"code": "unauthorized", "retryable": False}))

    def test_a_refusal_arrives_even_when_the_body_was_not_read(self):
        body = b"x" * (worker.MAX_BODY_BYTES + 1)
        for _ in range(20):
            self.assertEqual(self.raw("POST", "/v1/ingest", body, {"Authorization": "Bearer wrong"})[0], 401)
            self.assertEqual(self.post("ingest", body)[0], 413)

    def test_broken_bodies_are_invalid_requests(self):
        for body in (b"", b"not json", b"[]", b"null", b'{"schema_version":"1"', b"\xff\xfe",
                     b"[" * 100000, json.dumps(LIST_BODY).replace("{", '{"schema_version":"1",', 1).encode()):
            with self.subTest(body[:20]):
                self.assertEqual(self.post("list", body), (422, {"code": "invalid_request", "retryable": False}))

    def test_transfer_encoding_is_refused(self):
        body = json.dumps(LIST_BODY).encode()  # valid if only Content-Length counted
        headers = {"Authorization": "Bearer " + TOKEN, "Content-Length": str(len(body))}
        self.assertEqual(self.raw("POST", "/v1/list", body, headers)[0], 200)
        self.assertEqual(self.raw("POST", "/v1/list", body, {**headers, "Transfer-Encoding": "chunked"}),
                         (422, {"code": "invalid_request", "retryable": False}))

    def test_half_a_character_is_refused(self):
        self.assertEqual(self.post("ingest", ingest_body(content="\ud800"))[0], 422)

    def test_oversized_body_is_refused_before_it_is_read(self):
        headers = {"Authorization": "Bearer " + TOKEN, "Content-Length": str(worker.MAX_BODY_BYTES + 1)}
        self.assertEqual(self.raw("POST", "/v1/list", None, headers),
                         (413, {"code": "request_too_large", "retryable": False}))

    def test_unknown_routes_and_methods_answer_in_json(self):
        self.assertEqual(self.post("nothing", {})[0], 404)
        self.assertEqual(self.raw("GET", "/v1/list")[0], 404)
        self.assertEqual(self.raw("PUT", "/v1/list")[0], 501)


class SlowStore(worker.InMemoryStore):
    """Holds the first write until the test lets it go."""

    def __init__(self):
        super().__init__()
        self.entered, self.release, self.writes = threading.Event(), threading.Event(), 0

    def ingest(self, scope, messages):
        self.writes += 1
        self.entered.set()
        self.release.wait(5)
        return super().ingest(scope, messages)


class ConcurrentTest(WorkerCase):
    store_class = SlowStore

    def test_two_copies_at_the_same_time_write_once(self):
        results = []
        threads = [threading.Thread(target=lambda: results.append(self.post("ingest", ingest_body())))
                   for _ in range(4)]
        for thread in threads:
            thread.start()
        self.assertTrue(self.store.entered.wait(5))
        time.sleep(0.3)  # let the other copies arrive while the first is writing
        self.store.release.set()
        for thread in threads:
            thread.join()
        self.assertEqual(self.store.writes, 1)
        self.assertEqual(len(results), 4)
        self.assertTrue(all(result == results[0] and result[0] == 200 for result in results), results)


class FailingStore(worker.InMemoryStore):
    error = None

    def ingest(self, scope, messages):
        if self.error:
            raise self.error
        return super().ingest(scope, messages)


class FailureTest(WorkerCase):
    store_class = FailingStore

    def test_a_failed_write_can_be_retried_with_the_same_id(self):
        self.store.error = worker.StoreUnavailable()
        self.assertEqual(self.post("ingest", ingest_body()),
                         (503, {"code": "store_unavailable", "retryable": True}))
        self.store.error = None
        self.assertEqual(self.post("ingest", ingest_body())[0], 200)
        self.assertEqual(len(self.post("list", LIST_BODY)[1]["memories"]), 1)

    def test_an_unexpected_error_reveals_nothing(self):
        self.store.error = RuntimeError("secret detail")
        stderr, sys.stderr = sys.stderr, open(os.devnull, "w")
        try:
            got = self.post("ingest", ingest_body())
        finally:
            sys.stderr.close()
            sys.stderr = stderr
        self.assertEqual(got, (500, {"code": "internal_error", "retryable": False}))


class StartupTest(unittest.TestCase):
    def start(self, **env):
        clean = {k: v for k, v in os.environ.items() if not k.startswith("BRIDGE_")}
        return subprocess.run([sys.executable, worker.__file__], env={**clean, **env},
                              capture_output=True, text=True, timeout=10)

    def test_bad_configuration_stops_before_listening(self):
        cases = [{}, {"BRIDGE_WORKER_TOKEN": "short"}, {"BRIDGE_WORKER_TOKEN": "has spaces in the secret"}]
        cases += [{"BRIDGE_WORKER_TOKEN": TOKEN, "BRIDGE_WORKER_ADDRESS": address}
                  for address in ("0.0.0.0:8090", "localhost:8090", "192.168.0.1:8090", "127.0.0.1", "127.0.0.1:99999")]
        cases += [{"BRIDGE_WORKER_TOKEN": TOKEN, "BRIDGE_WORKER_OLLAMA_ADDRESS": address}
                  for address in ("192.168.0.1:11434", "localhost:11434")]
        cases.append({"BRIDGE_WORKER_TOKEN": TOKEN, "BRIDGE_WORKER_MEM0_MODEL": "m"})
        for env in cases:
            with self.subTest(env):
                done = self.start(**env)
                self.assertEqual((done.returncode, done.stdout), (2, ""))
                self.assertNotIn(env.get("BRIDGE_WORKER_TOKEN", "unset"), done.stderr)


if __name__ == "__main__":
    unittest.main()
