"""S3-3 tests. A fake stands in for Mem0, so they need no model or package:

    python -m unittest discover -s worker -k Mem0Step1
"""

import http.server
import json
import os
import sqlite3
import tempfile
import threading
import types
import unittest
from unittest import mock

from mem0_store import MIN_CONTEXT, SOURCE, Mem0Store, check_ollama, open_mem0, scope_key, strict_chat
from memory_types import Memory, Scope, SourceMessage, StoreUnavailable

HERE = Scope("lab-a", "user-1", "s1")
OTHER = Scope("lab-a", "user-1", "s2")


class FakeMem0:
    """Answers in the shape of mem0ai 2.2.1. Like it, only ever adds."""

    def __init__(self):
        self.items, self.calls = [], []
        self.db = types.SimpleNamespace(connection=sqlite3.connect(":memory:"))
        self.db.connection.execute("CREATE TABLE messages (session_scope, content)")
        self.db.connection.execute("CREATE TABLE history (memory_id, is_deleted)")

    def add(self, messages, *, user_id, metadata):
        self.calls.append((messages, user_id, metadata))
        text = messages[0]["content"]
        if text == "explode":
            raise RuntimeError("model unavailable")
        self.db.connection.execute("INSERT INTO messages VALUES (?, ?)", ("user_id=" + user_id, text))
        if text == "Hello.":  # nothing worth remembering
            return {"results": []}
        new = []
        for fact in text.split("; "):  # one message may hold several facts
            number = len(self.calls) * 10 + len(new)
            self.items.append({"id": f"uuid-{number}", "memory": "User said: " + fact, "user_id": user_id,
                               "metadata": dict(metadata), "created_at": f"{number:05}"})
            new.append({"id": f"uuid-{number}", "memory": "User said: " + fact, "event": "ADD"})
        return {"results": new}

    def _in(self, filters):
        return [item for item in self.items if item["user_id"] == filters["user_id"]]

    def search(self, query, *, top_k, filters):
        found = self._in(filters)[::-1]  # an order of its own, which must be kept
        return {"results": [dict(item, score=0.5) for item in found[:top_k]]}

    def get_all(self, *, filters, top_k):
        return {"results": self._in(filters)[:top_k]}

    def delete(self, memory_id):
        self.items = [item for item in self.items if item["id"] != memory_id]

    def delete_all(self, *, user_id):
        self.items = [item for item in self.items if item["user_id"] != user_id]


def message(number, text):
    return SourceMessage(f"user{number}", "user", text)


class Case(unittest.TestCase):
    def setUp(self):
        self.mem0 = FakeMem0()
        self.addCleanup(self.mem0.db.connection.close)
        self.store = Mem0Store(self.mem0)


class Mem0Step1Remember(Case):
    def test_what_is_sent_to_mem0(self):
        self.store.ingest(HERE, [message(1, "The deadline is November 12.")])
        self.assertEqual(self.mem0.calls, [([{"role": "user", "content": "The deadline is November 12."}],
                                            scope_key(HERE), {SOURCE: "user1"})])

    def test_mem0_words_come_back_with_our_source(self):
        self.assertEqual(self.store.ingest(HERE, [message(1, "The deadline is November 12.")]),
                         [Memory("uuid-10", "User said: The deadline is November 12.", ("user1",))])

    def test_one_message_may_become_none_or_several(self):
        self.assertEqual(self.store.ingest(HERE, [message(1, "Hello.")]), [])
        added = self.store.ingest(HERE, [message(2, "I like tea; I live in Fukuoka")])
        self.assertEqual([m.source_ids for m in added], [("user2",), ("user2",)])

    def test_a_correction_leaves_both(self):
        self.store.ingest(HERE, [message(1, "It is the 12th."), message(2, "It is the 15th.")])
        self.assertEqual([m.source_ids for m in self.store.list(HERE)], [("user1",), ("user2",)])

    def test_nothing_is_left_when_a_later_message_fails(self):
        with self.assertRaises(StoreUnavailable):
            self.store.ingest(HERE, [message(1, "It is the 12th."), message(2, "explode")])
        self.assertEqual(self.store.list(HERE), [])

    def test_a_failed_ingest_leaves_no_message_for_the_retry(self):
        self.store.ingest(HERE, [message(1, "Kept.")])
        with self.assertRaises(StoreUnavailable):
            self.store.ingest(HERE, [message(2, "Undone."), message(3, "explode")])
        rows = self.mem0.db.connection.execute("SELECT content FROM messages").fetchall()
        self.assertEqual(rows, [("Kept.",)])


class Mem0Step2Search(Case):
    def setUp(self):
        super().setUp()
        self.store.ingest(HERE, [message(1, "It is the 12th."), message(2, "It is the 15th.")])

    def test_keeps_the_order_and_the_sources(self):
        self.assertEqual(self.store.search(HERE, "When?", 5),
                         [Memory("uuid-20", "User said: It is the 15th.", ("user2",)),
                          Memory("uuid-10", "User said: It is the 12th.", ("user1",))])

    def test_limit(self):
        self.assertEqual(len(self.store.search(HERE, "When?", 1)), 1)

    def test_another_scope_finds_nothing(self):
        self.assertEqual(self.store.search(OTHER, "When?", 5), [])


class Mem0FailureTest(Case):
    def test_a_failure_in_mem0_means_unavailable(self):
        def broken(*args, **kwargs):
            raise RuntimeError("no model")
        self.mem0.search = self.mem0.get_all = broken
        with self.assertRaises(StoreUnavailable):
            self.store.search(HERE, "When?", 5)
        with self.assertRaises(StoreUnavailable):
            self.store.list(HERE)


class StrictChatTest(unittest.TestCase):
    def ask(self, content, done_reason="stop"):
        def chat(**kwargs):
            self.assertEqual(kwargs, {"model": "m", "think": False})
            return {"message": {"content": content}, "done_reason": done_reason}
        return strict_chat(chat)(model="m")

    def test_a_memory_list_passes_even_when_empty(self):
        for content in ('{"memory": []}', '{"memory": [{"text": "x"}]}'):
            self.assertEqual(self.ask(content)["message"]["content"], content)

    def test_no_memory_list_is_an_error_not_nothing(self):
        for content in ("{\n\n}", "", "not json", "[]", '{"memory": null}'):
            with self.subTest(content), self.assertRaises(ValueError):
                self.ask(content)
        with self.assertRaises(ValueError):
            self.ask('{"memory": []}', done_reason="length")


class CheckOllamaTest(unittest.TestCase):
    def check(self, context, models=("llm:8b", "emb:latest")):
        case = self
        self.seen = []

        class Handler(http.server.BaseHTTPRequestHandler):
            def answer(self):
                self.rfile.read(int(self.headers.get("Content-Length", 0)))
                case.seen.append(self.path)
                data = json.dumps({"models": [{"name": n, "context_length": context} for n in models]}).encode()
                self.send_response(200)
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            do_GET = do_POST = answer

            def log_message(self, *args):
                pass

        server = http.server.HTTPServer(("127.0.0.1", 0), Handler)
        thread = threading.Thread(target=server.serve_forever, kwargs={"poll_interval": 0.01})
        thread.start()
        try:
            check_ollama("http://127.0.0.1:%d" % server.server_port, "llm:8b", "emb")
        finally:
            server.shutdown()
            thread.join()
            server.server_close()

    def test_ready(self):
        self.check(MIN_CONTEXT)

    def test_short_context_is_refused(self):
        with self.assertRaisesRegex(ValueError, "OLLAMA_CONTEXT_LENGTH"):
            self.check(4096)

    def test_missing_model_is_refused_and_never_downloaded(self):
        with self.assertRaisesRegex(ValueError, "does not have the model emb"):
            self.check(MIN_CONTEXT, models=("llm:8b",))
        self.assertEqual(self.seen, ["/api/tags"])


class Mem0DeleteTest(Case):
    def test_the_original_text_goes_too_and_other_scopes_stay(self):
        self.store.ingest(HERE, [message(1, "It is the 12th.")])
        self.store.ingest(OTHER, [message(1, "It is the 20th.")])
        self.assertEqual(self.store.delete(HERE), 1)
        self.assertEqual(self.store.list(HERE), [])
        self.assertEqual(len(self.store.list(OTHER)), 1)
        self.assertEqual(self.mem0.db.connection.execute("SELECT content FROM messages").fetchall(),
                         [("It is the 20th.",)])


    def test_the_history_of_deleted_memories_goes_too(self):
        db, delete_all = self.mem0.db.connection, self.mem0.delete_all
        db.execute("INSERT INTO history VALUES ('gone', 0), ('kept', 0)")

        def delete_and_log(**kwargs):  # like Mem0, which keeps the old text in history
            delete_all(**kwargs)
            db.execute("INSERT INTO history VALUES ('gone', 1)")
        self.mem0.delete_all = delete_and_log
        self.store.delete(HERE)
        self.assertEqual(db.execute("SELECT * FROM history").fetchall(), [("kept", 0)])


class OpenMem0Test(unittest.TestCase):
    def test_no_telemetry_and_a_strict_model(self):
        at_import = []
        client = types.SimpleNamespace(chat=lambda **kwargs: {"message": {"content": "{}"}, "done_reason": "stop"})

        class Memory:
            @staticmethod
            def from_config(config):
                return types.SimpleNamespace(llm=types.SimpleNamespace(client=client))

        class Package(types.ModuleType):
            def __getattr__(self, name):  # runs when open_mem0 imports Memory
                if name != "Memory":
                    raise AttributeError(name)
                at_import.append((os.environ.get("MEM0_TELEMETRY"), os.path.dirname(os.environ.get("MEM0_DIR", ""))))
                return Memory

        qdrant = types.ModuleType("qdrant_client")
        qdrant.QdrantClient = lambda location: None
        with tempfile.TemporaryDirectory() as folder, mock.patch.object(tempfile, "tempdir", folder), \
                mock.patch.dict("sys.modules", mem0=Package("mem0"), qdrant_client=qdrant), \
                mock.patch.dict("os.environ"):
            os.environ.pop("MEM0_TELEMETRY", None)
            os.environ.pop("MEM0_DIR", None)
            mem0 = open_mem0("http://127.0.0.1:1", "llm", "emb", 3)
        self.assertEqual(at_import, [("False", folder)])
        with self.assertRaises(ValueError):  # the plain client would accept this answer
            mem0.llm.client.chat(model="llm")


class Mem0ScopeKeyTest(unittest.TestCase):
    def test_similar_scopes_stay_apart(self):
        scopes = [Scope("a", "b", "c"), Scope("a:b", "c", "c"), Scope("a", "b:c", "c"), Scope("a", "b", " c"),
                  Scope("a", "b", "c d")]
        self.assertEqual(len({scope_key(scope) for scope in scopes}), len(scopes))


if __name__ == "__main__":
    unittest.main()
