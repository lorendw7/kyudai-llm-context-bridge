"""A store that lets Mem0 OSS decide what to remember (S3-3).

Core item: the user writes _remember and search. The rules are fixed by
test_mem0_store.py. Mem0 2.x only adds memories: after a correction the old
fact stays, and this store does not hide that.
"""

from __future__ import annotations

import functools
import hashlib
import json
import os
import tempfile
import urllib.request
from typing import Any

from memory_types import Memory, Scope, SourceMessage, StoreUnavailable

# The key under which each memory keeps the ID of its original message.
SOURCE = "source_id"


def scope_key(scope: Scope) -> str:
    """One Mem0 user_id per scope: a fingerprint, because Mem0 trims IDs and
    refuses spaces. JSON keeps ("a", "b:c") and ("a:b", "c") apart."""
    parts = json.dumps([scope.lab_id, scope.user_id, scope.session_id])
    return hashlib.sha256(parts.encode()).hexdigest()


def _reports_failure(method):
    """A failure inside Mem0 means "try again later", not an internal error."""
    @functools.wraps(method)
    def wrapped(*args, **kwargs):
        try:
            return method(*args, **kwargs)
        except StoreUnavailable:
            raise
        except Exception as error:
            raise StoreUnavailable(f"Mem0 failed: {type(error).__name__}") from None
    return wrapped


class Mem0Store:
    def __init__(self, mem0: Any) -> None:
        self._mem0 = mem0

    def _remember(self, scope: Scope, message: SourceMessage) -> list[Memory]:
        """Give one message to Mem0. Returns the memories it made, maybe none."""
        answer = self._mem0.add(
            [{"role": message.role, "content": message.content}],
            user_id=scope_key(scope),
            metadata={SOURCE: message.id},
        )

        memories = []
        for item in answer["results"]:
            memories.append(Memory(
                id=item["id"],
                text=item["memory"],
                source_ids=(message.id,),
            ))
        return memories

    @_reports_failure
    def search(self, scope: Scope, query: str, limit: int) -> list[Memory]:
        """At most limit memories of this scope, in Mem0's order."""
        answer = self._mem0.search(
            query,                                
            top_k=limit,                          
            filters={"user_id": scope_key(scope)},
        )

        memories = []
        for item in answer["results"]:
            memories.append(Memory(
                id=item["id"],
                text=item["memory"],
                source_ids=(item["metadata"]["source_id"],),
            ))
        return memories

    def ingest(self, scope: Scope, messages: list[SourceMessage]) -> list[Memory]:
        # One message at a time, so every memory has exactly one source. Mem0
        # still shows its model the last ten messages of the scope.
        added: list[Memory] = []
        db = self._mem0.db.connection
        last = db.execute("SELECT COALESCE(MAX(rowid), 0) FROM messages").fetchone()[0]
        try:
            for message in messages:
                added.extend(self._remember(scope, message))
        except Exception as error:
            for memory in added:  # leave nothing half done
                self._mem0.delete(memory.id)
            with db:  # Mem0 would show its model these messages again on a retry
                db.execute("DELETE FROM messages WHERE session_scope = ? AND rowid > ?",
                           ("user_id=" + scope_key(scope), last))
            raise StoreUnavailable(f"Mem0 failed: {type(error).__name__}") from None
        return added

    @_reports_failure
    def list(self, scope: Scope) -> list[Memory]:
        found = self._mem0.get_all(filters={"user_id": scope_key(scope)}, top_k=10_000)["results"]
        found.sort(key=lambda item: item["created_at"])
        return [Memory(item["id"], item["memory"], (item["metadata"][SOURCE],)) for item in found]

    @_reports_failure
    def delete(self, scope: Scope) -> int:
        count = len(self.list(scope))
        self._mem0.delete_all(user_id=scope_key(scope))
        # delete_all keeps the original text in two other tables. The worker
        # holds them in memory only, but deleted text must not reach a model.
        with self._mem0.db.connection as db:
            db.execute("DELETE FROM messages WHERE session_scope = ?", ("user_id=" + scope_key(scope),))
            db.execute("DELETE FROM history WHERE is_deleted = 1 OR memory_id IN "
                       "(SELECT memory_id FROM history WHERE is_deleted = 1)")
        return count


# Mem0's instructions alone take about 8000 tokens, and Ollama cuts what does
# not fit without a word.
MIN_CONTEXT = 16384


def check_ollama(ollama_url: str, llm: str, embedding_model: str) -> None:
    """Refuse to start when Mem0 would misbehave quietly: a missing model
    (Mem0 downloads the embedding model by itself) or too short a context."""
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))

    def ask(path: str, body: dict | None = None) -> dict:
        data = None if body is None else json.dumps(body).encode()
        with opener.open(urllib.request.Request(ollama_url + path, data), timeout=300) as response:
            return json.load(response)

    def full(name: str) -> str:
        return name if ":" in name else name + ":latest"

    present = {model["name"] for model in ask("/api/tags")["models"]}
    for name in (llm, embedding_model):
        if full(name) not in present:
            raise ValueError(f"Ollama does not have the model {name}")
    ask("/api/generate", {"model": llm, "stream": False})  # only loads it
    context = {model["name"]: model.get("context_length", 0) for model in ask("/api/ps")["models"]}
    if context.get(full(llm), 0) < MIN_CONTEXT:
        raise ValueError(f"start Ollama with OLLAMA_CONTEXT_LENGTH={MIN_CONTEXT} or more")


def strict_chat(chat):
    """Wraps the Ollama call Mem0 uses to extract memories.

    Observed on 2026-12-25 with qwen3:8b: with thinking on, the model often
    answered an empty {}, which Mem0 takes for "nothing to remember". So
    thinking is off, and an answer without a memory list is an error."""
    @functools.wraps(chat)
    def wrapped(**kwargs):
        response = chat(**kwargs, think=False)
        try:
            complete = isinstance(json.loads(response["message"]["content"])["memory"], list)
        except (ValueError, KeyError, TypeError):
            complete = False
        if not complete or response["done_reason"] != "stop":
            raise ValueError("the model's answer has no complete memory list")
        return response
    return wrapped


def open_mem0(ollama_url: str, llm: str, embedding_model: str, dimensions: int) -> Any:
    """A Mem0 that lives in this process and talks only to the local Ollama.
    Call check_ollama first."""
    # Both are read when mem0 is imported, so they are set before that.
    os.environ["MEM0_TELEMETRY"] = "False"
    os.environ["MEM0_DIR"] = tempfile.mkdtemp(prefix="bridge-mem0-")
    from mem0 import Memory as Mem0
    from qdrant_client import QdrantClient

    mem0 = Mem0.from_config({
        "llm": {"provider": "ollama", "config": {
            "model": llm, "ollama_base_url": ollama_url, "temperature": 0, "max_tokens": 4000}},
        "embedder": {"provider": "ollama", "config": {
            "model": embedding_model, "ollama_base_url": ollama_url, "embedding_dims": dimensions}},
        "vector_store": {"provider": "qdrant", "config": {
            "client": QdrantClient(":memory:"), "collection_name": "memories",
            "embedding_model_dims": dimensions}},
        "history_db_path": ":memory:",
    })
    mem0.llm.client.chat = strict_chat(mem0.llm.client.chat)
    return mem0
