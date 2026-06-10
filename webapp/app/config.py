"""Configuration for the WAL demo web app.

Loads the same ``.env`` the Makefile uses (so DSNs stay consistent with the demo)
plus a few app-only settings. The repo root is located by walking up from this
file until a ``Makefile`` is found, so ``make``/``docker compose`` run in the
right directory regardless of where uvicorn was started.
"""

from __future__ import annotations

import os
from dataclasses import dataclass
from pathlib import Path

from dotenv import load_dotenv


def _find_repo_root(start: Path) -> Path:
    for parent in [start, *start.parents]:
        if (parent / "Makefile").is_file():
            return parent
    # Fallback: parent of the webapp/ dir.
    return start.parents[1]


# webapp/app/config.py -> repo root is two levels up from app/.
_THIS = Path(__file__).resolve()
REPO_ROOT = Path(os.environ.get("DEMO_MAKE_DIR", _find_repo_root(_THIS.parent)))

# Load .env from the repo root if present (does not override real env vars).
load_dotenv(REPO_ROOT / ".env")


def _int(name: str, default: int) -> int:
    try:
        return int(os.environ.get(name, default))
    except ValueError:
        return default


def _bool(name: str, default: bool) -> bool:
    v = os.environ.get(name)
    if v is None:
        return default
    return v.strip().lower() in {"1", "true", "yes", "on"}


@dataclass(frozen=True)
class Config:
    repo_root: Path = REPO_ROOT

    # DSNs — the source/target ordinary SQL connections (normal psycopg URLs).
    source_dsn: str = os.environ.get(
        "PG_SOURCE_DSN",
        "postgres://postgres:postgres@localhost:5433/waldemo?sslmode=disable",
    )
    target_dsn: str = os.environ.get(
        "PG_TARGET_DSN",
        "postgres://postgres:postgres@localhost:5434/waldemo?sslmode=disable",
    )

    slot: str = os.environ.get("PG_SLOT", "wal_demo_slot")
    publication: str = os.environ.get("PG_PUBLICATION", "wal_demo_pub")

    poll_interval_ms: int = _int("DEMO_POLL_INTERVAL_MS", 1000)
    consumer_ready_timeout_s: int = _int("DEMO_CONSUMER_READY_TIMEOUT_S", 30)
    graceful_stop_timeout_s: int = _int("DEMO_GRACEFUL_STOP_TIMEOUT_S", 15)
    producer_stop_timeout_s: int = _int("DEMO_PRODUCER_STOP_TIMEOUT_S", 5)
    include_clean: bool = _bool("DEMO_INCLUDE_CLEAN", False)

    container_source: str = "wal_demo_src"
    container_target: str = "wal_demo_dst"
    container_filter: str = "wal_demo"  # docker name filter for verification


config = Config()
