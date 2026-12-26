"""S3-2 tests. The fake embedder has a fixed vector per sentence, so they run
without a model. Run one step at a time from the repository root:

    python -m unittest discover -s worker -k Step1
"""

import http.server
import json
import threading
import unittest

from memory_types import Scope, SourceMessage, StoreUnavailable
from ollama_embedder import OllamaEmbedder
from semantic_store import SemanticStore, similarity

DEADLINE = "The deadline is November 15."
FOOD = "I like ramen."
WEATHER = "It rained all day."
QUESTION = "When do I hand in the report?"  # shares no word with DEADLINE

# Imaginary meanings: [about dates, about food, about weather]
VECTORS = {
    DEADLINE: [0.9, 0.1, 0.0],
    FOOD: [0.0, 2.0, 0.1],  # a long vector must not win by its length
    WEATHER: [0.2, 0.0, 0.9],
    QUESTION: [0.8, 0.2, 0.1],
}
HERE = Scope("lab-a", "user-1", "s1")


class FakeEmbedder:
    broken = False

    def embed(self, texts):
        if self.broken:
            raise StoreUnavailable()
        return [VECTORS[text] for text in texts]


def messages(*texts):
    return [SourceMessage(f"user{i}", "user", text) for i, text in enumerate(texts, 1)]


class Step1Similarity(unittest.TestCase):
    def test_same_direction_is_one_whatever_the_length(self):
        self.assertAlmostEqual(similarity([1.0, 2.0], [1.0, 2.0]), 1.0)
        self.assertAlmostEqual(similarity([1.0, 2.0], [10.0, 20.0]), 1.0)

    def test_unrelated_is_zero_and_opposite_is_minus_one(self):
        self.assertAlmostEqual(similarity([1.0, 0.0], [0.0, 1.0]), 0.0)
        self.assertAlmostEqual(similarity([1.0, 0.0], [-3.0, 0.0]), -1.0)

    def test_a_worked_example(self):
        self.assertAlmostEqual(similarity([3.0, 4.0], [4.0, 3.0]), 0.96)

    def test_a_zero_vector_is_zero_not_a_crash(self):
        self.assertEqual(similarity([0.0, 0.0], [1.0, 0.0]), 0.0)


class Step2Ingest(unittest.TestCase):
    def setUp(self):
        self.embedder = FakeEmbedder()
        self.store = SemanticStore(self.embedder)

    def test_each_message_becomes_a_memory_with_its_source(self):
        added = self.store.ingest(HERE, messages(DEADLINE, FOOD))
        self.assertEqual([(m.text, m.source_ids) for m in added], [(DEADLINE, ("user1",)), (FOOD, ("user2",))])
        self.assertEqual(self.store.list(HERE), added)

    def test_ids_are_never_reused(self):
        first = self.store.ingest(HERE, messages(DEADLINE))
        self.store.delete(HERE)
        second = self.store.ingest(HERE, messages(DEADLINE, FOOD))
        self.assertEqual(len({m.id for m in first + second}), 3)

    def test_a_second_ingest_keeps_the_first(self):
        self.store.ingest(HERE, messages(DEADLINE))
        self.store.ingest(HERE, messages(FOOD))
        self.assertEqual([m.text for m in self.store.list(HERE)], [DEADLINE, FOOD])

    def test_nothing_is_written_when_the_embedder_fails(self):
        self.embedder.broken = True
        with self.assertRaises(StoreUnavailable):
            self.store.ingest(HERE, messages(DEADLINE))
        self.assertEqual(self.store.list(HERE), [])


class Step3Search(unittest.TestCase):
    def setUp(self):
        self.store = SemanticStore(FakeEmbedder())
        self.store.ingest(HERE, messages(FOOD, WEATHER, DEADLINE))

    def test_closest_in_meaning_comes_first(self):
        found = self.store.search(HERE, QUESTION, 3)
        self.assertEqual([m.text for m in found], [DEADLINE, WEATHER, FOOD])

    def test_limit(self):
        self.assertEqual([m.text for m in self.store.search(HERE, QUESTION, 1)], [DEADLINE])

    def test_other_scopes_find_nothing(self):
        for other in (Scope("lab-b", "user-1", "s1"), Scope("lab-a", "user-2", "s1"), Scope("lab-a", "user-1", "s2")):
            with self.subTest(other):
                self.assertEqual(self.store.search(other, QUESTION, 3), [])
                self.assertEqual(self.store.list(other), [])


class EmbedderTest(unittest.TestCase):
    """The Ollama connection, against a fake server."""

    def setUp(self):
        case = self
        self.status, self.reply, self.seen = 200, {}, []

        class Handler(http.server.BaseHTTPRequestHandler):
            def do_GET(self):  # where a followed redirect would arrive
                case.seen.append((self.path, None))
                data = json.dumps(case.reply).encode()
                self.send_response(200)
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            def do_POST(self):
                body = self.rfile.read(int(self.headers["Content-Length"]))
                case.seen.append((self.path, json.loads(body)))
                data = json.dumps(case.reply).encode()
                self.send_response(case.status)
                self.send_header("Content-Length", str(len(data)))
                if case.status // 100 == 3:
                    self.send_header("Location", "/elsewhere")
                self.end_headers()
                self.wfile.write(data)

            def log_message(self, *args):
                pass

        self.server = http.server.HTTPServer(("127.0.0.1", 0), Handler)
        thread = threading.Thread(target=self.server.serve_forever, kwargs={"poll_interval": 0.01})
        thread.start()
        self.addCleanup(self.server.server_close)
        self.addCleanup(thread.join)
        self.addCleanup(self.server.shutdown)
        self.embedder = OllamaEmbedder("http://127.0.0.1:%d" % self.server.server_port, "test-model", timeout=5)

    def test_request_and_order(self):
        self.reply = {"embeddings": [[1, 0.5], [0, 1]]}
        self.assertEqual(self.embedder.embed(["a", "b"]), [[1, 0.5], [0, 1]])
        self.assertEqual(self.seen, [("/api/embed", {"model": "test-model", "input": ["a", "b"], "truncate": False})])

    def test_bad_answers_mean_unavailable(self):
        for status, reply in ((500, {}), (404, {"error": "no model"}), (307, {}), (200, []), (200, {}),
                              (200, {"embeddings": [[1, 2]]}), (200, {"embeddings": [[1], [1, 2]]}),
                              (200, {"embeddings": [[], []]}), (200, {"embeddings": [["x"], ["y"]]}),
                              (200, {"embeddings": [[float("nan")], [1.0]]})):
            with self.subTest(status=status, reply=reply):
                self.status, self.reply = status, reply
                with self.assertRaises(StoreUnavailable):
                    self.embedder.embed(["a", "b"])
        self.assertTrue(all(path == "/api/embed" for path, _ in self.seen))

    def test_redirects_are_not_followed(self):
        self.reply = {"embeddings": [[1.0]]}
        for self.status in (301, 302, 303, 307, 308):
            with self.subTest(self.status), self.assertRaises(StoreUnavailable):
                self.embedder.embed(["a"])
        self.assertEqual([path for path, _ in self.seen], ["/api/embed"] * 5)

    def test_no_server_means_unavailable(self):
        self.server.shutdown()
        self.server.server_close()
        with self.assertRaises(StoreUnavailable):
            self.embedder.embed(["a"])


if __name__ == "__main__":
    unittest.main()
