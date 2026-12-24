"""Turns text into vectors with an embedding model in a local Ollama (S3-2)."""

from __future__ import annotations

import json
import math
import urllib.error
import urllib.request

from memory_types import StoreUnavailable

MAX_RESPONSE_BYTES = 16 * 1024 * 1024


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


class OllamaEmbedder:
    """base_url must already be checked to be on loopback by the caller."""

    def __init__(self, base_url: str, model: str, timeout: float = 60) -> None:
        self._url = base_url.rstrip("/") + "/api/embed"
        self._model = model
        self._timeout = timeout
        # No proxy and no redirects: the text stays on this machine.
        self._opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), _NoRedirect)

    def embed(self, texts: list[str]) -> list[list[float]]:
        """One vector per text, in the same order. All have the same length."""
        # truncate False: a text that is too long is an error, not cut silently.
        body = json.dumps({"model": self._model, "input": texts, "truncate": False}).encode()
        request = urllib.request.Request(self._url, body, {"Content-Type": "application/json"})
        try:
            with self._opener.open(request, timeout=self._timeout) as response:
                data = response.read(MAX_RESPONSE_BYTES + 1)
            if len(data) > MAX_RESPONSE_BYTES:
                raise ValueError("response too large")
            vectors = json.loads(data)["embeddings"]
            sizes = {len(vector) for vector in vectors}
            if len(vectors) != len(texts) or len(sizes) != 1 or 0 in sizes:
                raise ValueError("wrong number or size of vectors")
            if not all(type(x) in (int, float) and math.isfinite(x) for vector in vectors for x in vector):
                raise ValueError("not finite numbers")
        except (OSError, ValueError, KeyError, TypeError) as error:
            raise StoreUnavailable(f"embedder failed: {type(error).__name__}") from None
        return vectors
