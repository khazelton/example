# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A change-data-capture (CDC) teaching demo with **two integrated parts**:

1. **Go CDC engine** (`cmd/`, `internal/`, Makefile-driven) — replicate an `orders`
   table between two separate PostgreSQL instances over **logical WAL decoding**. A
   producer writes to the **source** db; a consumer streams the source WAL off a
   logical replication slot, decodes `pgoutput` INSERT/UPDATE/DELETE messages, and
   replays them onto a duplicate table in a **target** db. Target is built entirely
   from the log — no app writes to it. Apply side hand-rolled in Go (no Debezium).
2. **Python web console** (`webapp/`, FastAPI + Uvicorn + vanilla JS) — a browser UI
   that drives the Go demo via the Make targets: Start/Stop/Pause buttons, a live
   sync badge (full-table compare), on-demand query snapshots, and an SSE log stream.

Go module: `github.com/aktis/postgres-wal-demo`, Go 1.25. Deps: `jackc/pglogrepl`
(replication protocol + pgoutput parsing), `jackc/pgx/v5` (SQL + raw `pgconn`).

Authoritative deep-dives in `docs/` — read before non-trivial work:
`docs/NARRATIVE.md` (CDC mechanics, slot lifecycle, §7 gotchas), `docs/WEBAPP_NARRATIVE.md`
(web console event flow), `docs/DEMO_WEBAPP_SPEC.md` (web app requirements/config),
`docs/GO_APP.md` / `docs/USER_GUIDE.md` (run guides).

## Commands

### Go demo (Makefile — `make help` lists targets)

Run order matters — **consumer before producer** (a slot does not back-fill; it only
streams WAL written after it was created):

```
make up          # start source(5433)+target(5434) postgres, wait until healthy
make consumer    # terminal 1 — ensures pub+slot on source, streams
make producer    # terminal 2 — random INSERT/UPDATE/DELETE on source every ~2s
make show        # both orders tables side by side
make diff        # IN SYNC ✓ / OUT OF SYNC ✗
```

Build / inspect / teardown: `make build` (`go build ./...`), `make vet`, `make slots`,
`make drop-slot` (force-drop orphan slot if a consumer died uncleanly — an abandoned
slot pins WAL and fills the disk), `make psql-src` / `make psql-dst`, `make down`
(keep volumes), `make clean` (wipe data volumes). No Go test suite exists.

Config is env-driven: `make env` copies `.env.example` → `.env` (Makefile auto-loads
`.env`). To run a binary directly, export env first: `go run ./cmd/consumer`.

### Web console (`webapp/`, Python 3.11+, pip)

```
cd webapp && python3 -m venv .venv && source .venv/bin/activate && pip install -e .
python -m app        # or the installed `wal-demo-console` script; serves localhost:8000
```

Drives the Make targets from the browser — Start runs `make up` → waits healthchecks →
`make consumer` → waits for slot active → `make producer`. Pause/Resume SIGSTOP/SIGCONT
the consumer (simulate listener outage). Stop = graceful SIGINT producer then consumer
(drops slot) → `make down` → verify no stray containers/processes/slots. Ctrl-c on the
uvicorn server also tears down the demo. Knobs: `DEMO_HOST`, `DEMO_PORT`,
`DEMO_MAKE_DIR`, `DEMO_INCLUDE_CLEAN`, poll/timeout vars (see `DEMO_WEBAPP_SPEC.md`).

## Architecture

**Three DSNs — keep them straight (a common stumble):**
- `PG_SOURCE_DSN` — plain SQL conn to source. Producer uses this (a `pgxpool`).
- `PG_SOURCE_REPL_DSN` — **must carry `replication=database`** (different wire
  protocol). Consumer's raw `pgconn` for streaming. Reusing the plain DSN here fails.
- `PG_TARGET_DSN` — plain SQL conn to target. Consumer applies decoded changes here.

Go components:
- `cmd/producer/main.go` — source only. Creates `orders` (`id BIGSERIAL PRIMARY KEY`,
  `REPLICA IDENTITY DEFAULT`), loops random 50% INSERT / 30% UPDATE / 20% DELETE;
  UPDATE/DELETE fall back to INSERT when empty. Ctrl-c cancels context, exits clean.
- `cmd/consumer/main.go` — orchestration. Ensures target `orders` (`id BIGINT PRIMARY
  KEY` — value arrives from replication, not generated), `CREATE PUBLICATION … FOR ALL
  TABLES` (swallows SQLSTATE `42710` duplicate), logical slot via
  `pg_create_logical_replication_slot(…, 'pgoutput')`. Opens raw `pgconn` over
  `PG_SOURCE_REPL_DSN`, `IdentifySystem` → `StartReplication`, receive loop sends a
  `StandbyStatusUpdate` every ~10s, dispatches each `CopyData` frame by first byte.
- `cmd/consumer/apply.go` — decoder. Caches `RelationMessage` by relation ID; INSERT →
  `INSERT … ON CONFLICT (id) DO UPDATE` (idempotent upsert); UPDATE → `UPDATE … WHERE
  <key>` skipping unchanged-TOAST (`'u'`) cols; DELETE → `DELETE … WHERE <key>`. Key
  read from relation column flags, so any single/multi-column PK works. Values arrive
  as text (`proto_version '1'`), handed to pgx for coercion.
- `internal/config/config.go` — loads the three DSNs + slot/publication names +
  `PG_DROP_SLOT_ON_EXIT`. `Load()` requires `PG_SOURCE_DSN`; `RequireConsumer()` also
  requires the repl + target DSNs.

Web console (`webapp/app/`): `main.py` (FastAPI routes + SSE streams), `manager.py`
(`DemoManager` state machine — process lifecycle, verification; launches binaries with
`start_new_session=True` to signal the whole process group), `db.py` (psycopg reads,
full-table `in_sync` compare), `config.py` (loads repo `.env` + `DEMO_*` knobs),
`static/` + `templates/` (UI, no build step). Runtime pids/logs land in `.demo-run/`
(gitignored).

`docker-compose.yml` — two `postgres:16` containers. Source overrides
`wal_level=logical` plus `max_wal_senders`/`max_replication_slots` via `command:`
flags. Target is stock.

## Things that bite (full list in NARRATIVE §7)

- **`wal_level=logical` is required on the source** and needs a *restart* — set via
  compose `command:` flags, not a `pg_reload_conf()` reload.
- **An abandoned slot retains WAL forever** and fills the disk. Graceful shutdown
  drops it; `make slots` to inspect, `make drop-slot` to rescue.
- **Dropping an *active* slot fails** (SQLSTATE `55006`). Consumer closes the repl
  conn first, then `dropSlot` retries with backoff while the walsender releases async.
- **`go run prog & kill $!` does NOT kill the program** — `go run` is a wrapper; the
  compiled child (holding the slot) outlives it. Use ctrl-c, or `go build` + signal
  the binary. (The web app's `DemoManager` solves this with `start_new_session=True`.)
- **Replica identity keys UPDATE/DELETE.** `orders` has a PK so the key ships with
  every change. A keyless table needs `REPLICA IDENTITY FULL` or UPDATE/DELETE error
  while INSERTs still flow (confusing half-working state).
- **Set `PG_DROP_SLOT_ON_EXIT=false`** to keep the slot and resume from its stored LSN
  across restarts (real CDC behavior); default `true` drops it as a demo convenience.
- **`docs/demoAppXcrpt.md` is a session transcript / audit artifact**, not core code —
  don't treat it as a spec.

## Conventions

- Branch per change, open a PR — **no direct pushes to `main`**.
