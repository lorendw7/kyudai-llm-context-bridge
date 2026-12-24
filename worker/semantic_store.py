"""A store that searches by closeness in meaning (S3-2).

Core item: the user writes similarity, ingest and search. The rules are
fixed by test_semantic_store.py.
"""

from __future__ import annotations

import math
from typing import Protocol

from memory_types import Memory, Scope, SourceMessage


class Embedder(Protocol):
    def embed(self, texts: list[str]) -> list[list[float]]: ...


def similarity(a: list[float], b: list[float]) -> float:
    """How close two vectors point: 1 same direction, 0 unrelated, -1 opposite."""
    dot = 0.0
    sum_a = 0.0
    sum_b = 0.0
    for x, y in zip(a, b):
        dot += x * y
        sum_a += x * x
        sum_b += y * y

    length_a = math.sqrt(sum_a)
    length_b = math.sqrt(sum_b)

    if length_a == 0 or length_b == 0:
        return 0.0
    return dot / (length_a * length_b)


class SemanticStore:
    def __init__(self, embedder: Embedder) -> None:
        self._embedder = embedder
        # Each scope has its own list of (memory, vector) pairs.
        self._items: dict[Scope, list[tuple[Memory, list[float]]]] = {}
        self._next = 1

    def ingest(self, scope: Scope, messages: list[SourceMessage]) -> list[Memory]:
        """Remember each message with its vector. Returns the new memories."""
        texts = [message.content for message in messages]
        vectors = self._embedder.embed(texts)

        added = []
        for message, vector in zip(messages, vectors):
            memory = Memory(
                id=f"mem-{self._next}",
                text=message.content,
                source_ids=(message.id,), 
            )
            self._next += 1
            self._items.setdefault(scope, []).append((memory, vector))
            added.append(memory)
        return added                               # ⑥ 交出清单

    def search(self, scope: Scope, query: str, limit: int) -> list[Memory]:
        """At most limit memories of this scope, closest in meaning first."""
        items = self._items.get(scope, [])
        if not items:
            return []

        query_vector = self._embedder.embed([query])[0]

        scored = []
        for memory, vector in items:
            score = similarity(vector, query_vector)
            scored.append((score, memory))

        scored.sort(key=lambda pair: pair[0], reverse=True)
        return [memory for score, memory in scored[:limit]]

    def list(self, scope: Scope) -> list[Memory]:
        return [memory for memory, _ in self._items.get(scope, [])]

    def delete(self, scope: Scope) -> int:
        return len(self._items.pop(scope, []))
