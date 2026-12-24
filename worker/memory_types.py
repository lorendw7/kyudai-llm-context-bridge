"""Types shared by the memory worker and its stores."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class Scope:
    """Whose memory this is. Memories never cross a scope."""

    lab_id: str
    user_id: str
    session_id: str


@dataclass(frozen=True)
class SourceMessage:
    id: str
    role: str
    content: str


@dataclass(frozen=True)
class Memory:
    id: str
    text: str
    source_ids: tuple[str, ...]  # the messages it came from


class StoreUnavailable(Exception):
    """The store could not do the work and wrote nothing; try again later."""
