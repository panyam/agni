"""Errors raised by both transports."""

from __future__ import annotations

from typing import Any


class AgniError(Exception):
    """A call agni answered with an error, or could not answer at all.

    ``code`` is the Connect error code (``"invalid_argument"``, ``"not_found"``, ...) over HTTP, and
    ``"exit_<n>"`` from the CLI, where the process has no finer vocabulary. ``detail`` carries what
    the other side said verbatim: the Connect error body, or the CLI's stderr.

    Two details are parsed out of a Connect error, and each is None on an error without it.

    ``snapshot_unavailable`` is a ``SnapshotUnavailable`` naming a snapshot the server no longer
    holds or whose files changed. ``Client`` recovers from it (agni issue 1067).

    ``parts_unprepared`` is a ``PartsUnprepared`` from a ``--role serve`` host, naming a snapshot
    nobody prepared and the parts it lacked (agni issue 2628). It comes with
    ``failed_precondition``. A host that lists the ``prepare_on_demand`` feature takes
    ``SnapshotService.PrepareSnapshot`` for the snapshot, and the call can be asked again once its
    operation is done.
    """

    def __init__(
        self,
        message: str,
        *,
        code: str = "unknown",
        detail: str = "",
        snapshot_unavailable: Any = None,
        parts_unprepared: Any = None,
    ) -> None:
        super().__init__(message)
        self.code = code
        self.detail = detail
        self.snapshot_unavailable = snapshot_unavailable
        self.parts_unprepared = parts_unprepared

    def __str__(self) -> str:
        base = super().__str__()
        return f"{base}\n{self.detail}" if self.detail else base


class CliUnsupported(AgniError):
    """The CLI transport cannot express this call.

    Raised for an rpc no command maps to, and for a request field the mapped command has no flag
    for. Dropping a field silently would answer a different question from the one asked, which is
    worse than refusing, so the CLI transport refuses.
    """

    def __init__(self, message: str) -> None:
        super().__init__(message, code="unsupported_on_cli")
