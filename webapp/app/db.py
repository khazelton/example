"""Read-only access to the source and target ``orders`` tables.

Everything here is best-effort: during startup/shutdown a database or table may
not exist yet, which is reported as an empty result rather than an error so the
poll loop never crashes.
"""

from __future__ import annotations

import asyncio
from dataclasses import dataclass, field
from typing import Any

import psycopg

from .config import config

ORDERS_QUERY = (
    "SELECT id, total_cents, status, created_at FROM orders "
    "ORDER BY created_at DESC, id DESC"
)

# Button-driven snapshot: newest 10 rows, newest→oldest — same ordering as the
# live full read (ORDERS_QUERY) so the panels and sync badge agree.
ORDERS_SNAPSHOT_QUERY = (
    "SELECT * FROM orders ORDER BY created_at DESC, id DESC LIMIT 10"
)

SLOT_ACTIVE_QUERY = (
    "SELECT active FROM pg_replication_slots WHERE slot_name = %s"
)

SLOT_COUNT_QUERY = (
    "SELECT count(*) FROM pg_replication_slots WHERE slot_name = %s"
)


@dataclass
class TableSnapshot:
    rows: list[dict[str, Any]] = field(default_factory=list)
    available: bool = True  # False when the DB/table could not be read
    error: str | None = None

    @property
    def count(self) -> int:
        return len(self.rows)


def _read_orders(dsn: str, query: str = ORDERS_QUERY) -> TableSnapshot:
    try:
        with psycopg.connect(dsn, connect_timeout=2) as conn:
            with conn.cursor() as cur:
                try:
                    cur.execute(query)
                except psycopg.errors.UndefinedTable:
                    # Table not created yet — treat as empty, not an error.
                    return TableSnapshot(rows=[], available=True)
                cols = [d.name for d in cur.description]
                rows = [dict(zip(cols, r)) for r in cur.fetchall()]
                # created_at -> ISO string for JSON.
                for row in rows:
                    ca = row.get("created_at")
                    if ca is not None:
                        row["created_at"] = ca.isoformat(sep=" ", timespec="seconds")
                return TableSnapshot(rows=rows, available=True)
    except Exception as exc:  # noqa: BLE001 - surfaced to UI, never fatal
        return TableSnapshot(rows=[], available=False, error=str(exc))


def _sync_key(rows: list[dict[str, Any]]) -> list[tuple]:
    # Mirror `make diff`: compare (id, total_cents, status), ignore created_at.
    return [(r.get("id"), r.get("total_cents"), r.get("status")) for r in rows]


def read_both_sync() -> dict[str, Any]:
    src = _read_orders(config.source_dsn)
    tgt = _read_orders(config.target_dsn)
    in_sync = (
        src.available
        and tgt.available
        and _sync_key(src.rows) == _sync_key(tgt.rows)
    )
    return {
        "source": src.rows,
        "target": tgt.rows,
        "source_count": src.count,
        "target_count": tgt.count,
        "source_available": src.available,
        "target_available": tgt.available,
        "source_error": src.error,
        "target_error": tgt.error,
        "in_sync": in_sync,
    }


async def read_both() -> dict[str, Any]:
    """Async wrapper — runs the blocking reads in a thread."""
    return await asyncio.to_thread(read_both_sync)


def read_snapshot_sync() -> dict[str, Any]:
    """Newest-10 snapshot of both tables (newest→oldest), for the query button."""
    src = _read_orders(config.source_dsn, ORDERS_SNAPSHOT_QUERY)
    tgt = _read_orders(config.target_dsn, ORDERS_SNAPSHOT_QUERY)
    return {
        "source": src.rows,
        "target": tgt.rows,
        "source_available": src.available,
        "target_available": tgt.available,
        "source_error": src.error,
        "target_error": tgt.error,
    }


async def read_snapshot() -> dict[str, Any]:
    return await asyncio.to_thread(read_snapshot_sync)


def _scalar(dsn: str, query: str, *params: Any) -> Any:
    with psycopg.connect(dsn, connect_timeout=2) as conn:
        with conn.cursor() as cur:
            cur.execute(query, params)
            row = cur.fetchone()
            return row[0] if row else None


def slot_active_sync() -> bool:
    """True only if the slot exists AND a walsender holds it (consumer ready)."""
    try:
        return bool(_scalar(config.source_dsn, SLOT_ACTIVE_QUERY, config.slot))
    except Exception:  # noqa: BLE001
        return False


async def slot_active() -> bool:
    return await asyncio.to_thread(slot_active_sync)


def slot_present_sync() -> bool | None:
    """True/False if source reachable; None if source is down (slot gone with it)."""
    try:
        n = _scalar(config.source_dsn, SLOT_COUNT_QUERY, config.slot)
        return bool(n)
    except Exception:  # noqa: BLE001
        return None


async def slot_present() -> bool | None:
    return await asyncio.to_thread(slot_present_sync)
