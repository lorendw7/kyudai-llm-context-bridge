#!/usr/bin/env python3
"""Memory worker (S3-1): keeps memories for the Go bridge over loopback HTTP.

The contract is in PLAN.md ("Contract with the memory worker"), and its
examples are in contracts/memory-v1.json, which the Go and Python tests both
read. It uses only the standard library and keeps memories in this process:
everything is lost when it stops. With an embedding model it searches by
meaning (S3-2); without one it matches words, for tests. With a Mem0 model
as well, Mem0 decides what to remember (S3-3).

    BRIDGE_WORKER_TOKEN    shared secret, at least 16 characters (required)
    BRIDGE_WORKER_ADDRESS  loopback IP and port (default 127.0.0.1:8090)
    BRIDGE_WORKER_EMBEDDING_MODEL  Ollama embedding model, such as bge-m3
                                   (unset: word matching)
    BRIDGE_WORKER_MEM0_MODEL       Ollama model Mem0 uses to write memories,
                                   such as qwen3:8b (unset: no Mem0; needs the
                                   embedding model and requirements-mem0.txt)
    BRIDGE_WORKER_OLLAMA_ADDRESS   loopback IP and port of Ollama
                                   (default 127.0.0.1:11434)
"""

from __future__ import annotations

import hashlib
import hmac
import http.server
import ipaddress
import json
import os
import re
import socket
import sys
import threading
import time
from typing import Any, Callable, Protocol

from memory_types import Memory, Scope, SourceMessage, StoreUnavailable
from ollama_embedder import OllamaEmbedder
from semantic_store import SemanticStore

SCHEMA_VERSION = "1"
MAX_BODY_BYTES = 256 * 1024
MAX_ID_LENGTH = 200
MAX_MESSAGES = 100
MAX_SEARCH_LIMIT = 50
MIN_TOKEN_LENGTH = 16
LINGER_SECONDS = 2


class ContractError(Exception):
    """A refusal the contract defines."""

    def __init__(self, status: int, code: str, retryable: bool = False):
        super().__init__(code)
        self.status, self.code, self.retryable = status, code, retryable


class Store(Protocol):
    def ingest(self, scope: Scope, messages: list[SourceMessage]) -> list[Memory]: ...
    def search(self, scope: Scope, query: str, limit: int) -> list[Memory]: ...
    def list(self, scope: Scope) -> list[Memory]: ...
    def delete(self, scope: Scope) -> int: ...


class InMemoryStore:
    """Temporary store: one memory per message, searched by shared words.

    It does not understand meaning (S3-2) or corrections (S3-3).
    """

    def __init__(self) -> None:
        self._memories: dict[Scope, list[Memory]] = {}
        self._next = 1

    def ingest(self, scope: Scope, messages: list[SourceMessage]) -> list[Memory]:
        added = []
        for message in messages:
            added.append(Memory(f"mem-{self._next}", message.content, (message.id,)))
            self._next += 1
        self._memories.setdefault(scope, []).extend(added)
        return added

    def search(self, scope: Scope, query: str, limit: int) -> list[Memory]:
        wanted = _words(query)
        scored = []
        for position, memory in enumerate(self._memories.get(scope, [])):
            shared = len(wanted & _words(memory.text))
            if shared:
                scored.append((-shared, -position, memory))  # best, then newest
        scored.sort(key=lambda item: item[:2])
        return [memory for _, _, memory in scored[:limit]]

    def list(self, scope: Scope) -> list[Memory]:
        return list(self._memories.get(scope, []))

    def delete(self, scope: Scope) -> int:
        return len(self._memories.pop(scope, []))


def _words(text: str) -> set[str]:
    return set(re.findall(r"\w+", text.casefold()))


class MemoryService:
    """Validates requests and makes every write happen at most once.

    One lock covers the check, the store call and the record, so two copies
    of the same operation arriving together still write once.
    """

    def __init__(self, store: Store) -> None:
        self._store = store
        self._lock = threading.Lock()
        self._done: dict[tuple[Scope, str], tuple[str, dict[str, Any]]] = {}

    def ingest(self, body: Any) -> dict[str, Any]:
        fields = _fields(body, "operation_id", "messages")
        scope, operation_id = _scope(fields["scope"]), _identifier(fields["operation_id"])
        messages = _messages(fields["messages"])
        return self._once("ingest", scope, operation_id, body,
                          lambda: _memories(self._store.ingest(scope, messages)))

    def delete(self, body: Any) -> dict[str, Any]:
        fields = _fields(body, "operation_id")
        scope, operation_id = _scope(fields["scope"]), _identifier(fields["operation_id"])
        return self._once("delete", scope, operation_id, body,
                          lambda: {"schema_version": SCHEMA_VERSION, "deleted": self._store.delete(scope)})

    def search(self, body: Any) -> dict[str, Any]:
        fields = _fields(body, "query", "limit")
        scope, query, limit = _scope(fields["scope"]), _text(fields["query"]), fields["limit"]
        if type(limit) is not int or not 1 <= limit <= MAX_SEARCH_LIMIT:
            raise _invalid()
        with self._lock:
            return _memories(self._store.search(scope, query, limit))

    def list(self, body: Any) -> dict[str, Any]:
        scope = _scope(_fields(body)["scope"])
        with self._lock:
            return _memories(self._store.list(scope))

    def _once(self, kind: str, scope: Scope, operation_id: str, body: Any,
              write: Callable[[], dict[str, Any]]) -> dict[str, Any]:
        canonical = json.dumps([kind, body], sort_keys=True).encode()
        fingerprint = hashlib.sha256(canonical).hexdigest()
        with self._lock:
            recorded = self._done.get((scope, operation_id))
            if recorded is not None:
                if recorded[0] != fingerprint:
                    raise ContractError(409, "operation_conflict")
                return recorded[1]
            # A failed write is not recorded, so the same ID may be retried.
            # The record outlives delete: a late replay of an old ingest
            # returns its old result and does not bring the memory back.
            result = write()
            self._done[(scope, operation_id)] = (fingerprint, result)
            return result


def _invalid() -> ContractError:
    return ContractError(422, "invalid_request")


def _fields(body: Any, *names: str) -> dict[str, Any]:
    """Exactly these fields: unknown and missing ones are both refused."""
    if not isinstance(body, dict) or set(body) != {"schema_version", "scope", *names}:
        raise _invalid()
    if body["schema_version"] != SCHEMA_VERSION:
        raise _invalid()
    return body


def _text(value: Any) -> str:
    if not isinstance(value, str) or not value.strip():
        raise _invalid()
    try:
        value.encode("utf-8")  # JSON escapes can carry half a character
    except UnicodeEncodeError:
        raise _invalid() from None
    return value


def _identifier(value: Any) -> str:
    if len(_text(value)) > MAX_ID_LENGTH:
        raise _invalid()
    return value


def _scope(value: Any) -> Scope:
    if not isinstance(value, dict) or set(value) != {"lab_id", "user_id", "session_id"}:
        raise _invalid()
    return Scope(**{name: _identifier(part) for name, part in value.items()})


def _messages(value: Any) -> list[SourceMessage]:
    if not isinstance(value, list) or not 1 <= len(value) <= MAX_MESSAGES:
        raise _invalid()
    messages = []
    for item in value:
        if not isinstance(item, dict) or set(item) != {"id", "role", "content"}:
            raise _invalid()
        if item["role"] not in ("user", "assistant"):
            raise _invalid()
        messages.append(SourceMessage(_identifier(item["id"]), item["role"], _text(item["content"])))
    if len({message.id for message in messages}) != len(messages):
        raise _invalid()
    return messages


def _memories(memories: list[Memory]) -> dict[str, Any]:
    return {
        "schema_version": SCHEMA_VERSION,
        "memories": [{"id": m.id, "text": m.text, "source_ids": list(m.source_ids)} for m in memories],
    }


def _unique_keys(pairs: list[tuple[str, Any]]) -> dict[str, Any]:
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError("duplicate key")
    return result


class Handler(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    timeout = 10  # seconds a client may stay silent
    server: "MemoryServer"

    def do_GET(self) -> None:
        if self.path == "/health":
            self._reply(200, {"status": "ok", "service": "memory-worker"})
        else:
            self._refuse(ContractError(404, "not_found"))

    def do_POST(self) -> None:
        try:
            # Before anything else is read: an unknown caller learns nothing.
            if not self._authorized():
                raise ContractError(401, "unauthorized")
            service = self.server.service
            operation = {
                "/v1/ingest": service.ingest, "/v1/search": service.search,
                "/v1/list": service.list, "/v1/delete": service.delete,
            }.get(self.path)
            if operation is None:
                raise ContractError(404, "not_found")
            result = operation(self._body())
        except ContractError as error:
            self._refuse(error)
        except StoreUnavailable:
            self._refuse(ContractError(503, "store_unavailable", retryable=True))
        except OSError:
            self.close_connection = True  # the caller went away
        except Exception as error:  # never answer or log request content
            print(f"memory worker: internal error {type(error).__name__}", file=sys.stderr, flush=True)
            self._refuse(ContractError(500, "internal_error"))
        else:
            self._reply(200, result)

    def _authorized(self) -> bool:
        given = self.headers.get("Authorization", "").encode("utf-8", "surrogateescape")
        return hmac.compare_digest(given, b"Bearer " + self.server.token)

    def _body(self) -> Any:
        length = self.headers.get("Content-Length", "")
        if "Transfer-Encoding" in self.headers or not re.fullmatch(r"[0-9]{1,12}", length):
            raise _invalid()
        if int(length) > MAX_BODY_BYTES:
            raise ContractError(413, "request_too_large")
        try:
            return json.loads(self.rfile.read(int(length)).decode("utf-8"), object_pairs_hook=_unique_keys)
        except (ValueError, RecursionError):
            raise _invalid() from None

    def _refuse(self, error: ContractError) -> None:
        self.close_connection = True  # the body may not have been read
        self._reply(error.status, {"code": error.code, "retryable": error.retryable})
        self._finish_unread()

    def _finish_unread(self) -> None:
        """Let the caller receive the refusal before the connection closes.

        Closing while part of the request is unread resets the connection,
        and the caller may then lose the answer. So: say that we are done,
        then discard what still arrives, up to a limit in size and time.
        """
        deadline = time.monotonic() + LINGER_SECONDS
        remaining = 2 * MAX_BODY_BYTES
        try:
            self.wfile.flush()
            self.connection.shutdown(socket.SHUT_WR)
            while remaining > 0 and (left := deadline - time.monotonic()) > 0:
                self.connection.settimeout(left)
                data = self.connection.recv(65536)
                if not data:
                    break
                remaining -= len(data)
        except OSError:
            pass

    def _reply(self, status: int, value: dict[str, Any]) -> None:
        data = json.dumps(value).encode()
        try:
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(data)))
            if self.close_connection:
                self.send_header("Connection", "close")
            self.end_headers()
            self.wfile.write(data)
        except OSError:
            self.close_connection = True

    def send_error(self, code: int, message: str | None = None, explain: str | None = None) -> None:
        self._refuse(ContractError(code, "invalid_http"))  # JSON, not HTML

    def log_message(self, format: str, *args: Any) -> None:
        pass  # request lines are not logged


class MemoryServer(http.server.ThreadingHTTPServer):
    daemon_threads = True
    # On Windows address reuse lets a second process listen on the same port.
    allow_reuse_address = os.name != "nt"

    def server_bind(self) -> None:
        if os.name == "nt":
            self.socket.setsockopt(socket.SOL_SOCKET, socket.SO_EXCLUSIVEADDRUSE, 1)
        super().server_bind()

    def __init__(self, address: tuple[str, int], token: str, store: Store) -> None:
        self.token = token.encode()
        self.service = MemoryService(store)
        super().__init__(address, Handler)


def parse_address(name: str, raw: str) -> tuple[str, int]:
    host, separator, port = raw.rpartition(":")
    if not separator or not re.fullmatch(r"[0-9]{1,5}", port) or int(port) > 65535:
        raise ValueError(f"{name} must be a loopback IPv4 address and port")
    try:
        loopback = ipaddress.IPv4Address(host).is_loopback
    except ValueError:
        loopback = False
    if not loopback:
        raise ValueError(f"{name} must be a loopback IPv4 address and port")
    return host, int(port)


def main() -> int:
    token = os.environ.get("BRIDGE_WORKER_TOKEN", "")
    if len(token) < MIN_TOKEN_LENGTH or not re.fullmatch(r"[!-~]+", token):
        print("BRIDGE_WORKER_TOKEN must be at least 16 visible ASCII characters", file=sys.stderr)
        return 2
    try:
        address = parse_address("BRIDGE_WORKER_ADDRESS",
                                os.environ.get("BRIDGE_WORKER_ADDRESS") or "127.0.0.1:8090")
        ollama = parse_address("BRIDGE_WORKER_OLLAMA_ADDRESS",
                               os.environ.get("BRIDGE_WORKER_OLLAMA_ADDRESS") or "127.0.0.1:11434")
    except ValueError as error:
        print(error, file=sys.stderr)
        return 2
    model = os.environ.get("BRIDGE_WORKER_EMBEDDING_MODEL", "")
    store: Store = InMemoryStore()
    mem0_model = os.environ.get("BRIDGE_WORKER_MEM0_MODEL", "")
    if mem0_model and not model:
        print("BRIDGE_WORKER_MEM0_MODEL needs BRIDGE_WORKER_EMBEDDING_MODEL", file=sys.stderr)
        return 2
    if model:
        ollama_url = "http://%s:%d" % ollama
        embedder = OllamaEmbedder(ollama_url, model)
        store = SemanticStore(embedder)
        if mem0_model:
            from mem0_store import Mem0Store, check_ollama, open_mem0
            try:
                check_ollama(ollama_url, mem0_model, model)
                dimensions = len(embedder.embed(["size"])[0])
                store = Mem0Store(open_mem0(ollama_url, mem0_model, model, dimensions))
            except (OSError, ValueError, KeyError, ImportError, StoreUnavailable) as error:
                print(f"Mem0 cannot start: {error}", file=sys.stderr)
                return 1
    with MemoryServer(address, token, store) as server:
        print("Memory worker at http://%s:%d" % server.server_address[:2], flush=True)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            pass
    return 0


if __name__ == "__main__":
    sys.exit(main())
