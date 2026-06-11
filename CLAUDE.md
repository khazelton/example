# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A minimal change-data-capture (CDC) demo: replicate an `orders` table between two
separate PostgreSQL instances over **logical WAL decoding**. A producer writes to
the **source** db; a consumer streams the source WAL off a logical replication slot,
decodes the `pgoutput` INSERT/UPDATE/DELETE messages, and replays them onto a
duplicate table in a **target** db. The target is built entirely from the log — no
app writes to it directly. The apply side is hand-rolled in Go (no Debezium).

Module: `github.com/aktis/postgres-wal-demo`, Go 1.25. Deps: `jackc/pglogrepl`
(replication protocol + pgoutput parsing) and `jackc/pgx/v5` (SQL + raw `pgconn`).

`docs/NARRATIVE.md` is the authoritative deep-dive — read it for the full mental
model, the §7 gotchas list, and the end-to-end flow.

## Commands

Everything goes through the Makefile (`make help` lists targets). Demo run order
matters — **consumer before producer** (a slot does not back-fill; it only streams
WAL written after it was created):

```
make up          # start source(5433)+target(5434) postgres, wait until healthy
make consumer    # terminal 1 — ensures pub+slot on source, streams (empty so far)
make producer    # terminal 2 — random INSERT/UPDATE/DELETE on source every ~2s
make show        # both orders tables side by side
make diff        # IN SYNC ✓ / OUT OF SYNC ✗
```

Build / inspect / teardown:

```
make build       # go build ./...        (no test suite exists)
make vet         # go vet ./...
make slots       # list replication slots on source
make drop-slot   # force-drop slot if a consumer died uncleanly (orphan slot pins WAL)
make psql-src / psql-dst
make down        # stop, keep volumes;  make clean  also wipes data volumes
```

Config is env-driven (`make env` copies `.env.example` → `.env`; Makefile auto-loads
`.env`). To run a binary directly, env must be exported: `go run ./cmd/consumer`.

## Architecture

Three components, three DSNs — keep them straight (a common stumble):

- `cmd/producer/main.go` — connects to source only (`PG_SOURCE_DSN`, a `pgxpool`).
  Creates `orders` (`id BIGSERIAL PRIMARY KEY`, `REPLICA IDENTITY DEFAULT`), then
  loops random 50% INSERT / 30% UPDATE / 20% DELETE; UPDATE/DELETE fall back to
  INSERT when empty. ctrl-c cancels the context and exits clean.
- `cmd/consumer/main.go` — the orchestration. Setup: ensure target `orders`
  (`id BIGINT PRIMARY KEY` — value arrives from replication, not generated), ensure
  `CREATE PUBLICATION … FOR ALL TABLES` (swallows SQLSTATE `42710` duplicate), ensure
  logical slot via `pg_create_logical_replication_slot(…, 'pgoutput')`. Then opens a
  **raw `pgconn`** over `PG_SOURCE_REPL_DSN` (must carry `replication=database`),
  `IdentifySystem` → `StartReplication`, and runs the receive loop: sends a
  `StandbyStatusUpdate` every ~10s (keepalive + confirmed LSN), dispatches each
  `CopyData` frame by first byte (PrimaryKeepalive vs XLogData).
- `cmd/consumer/apply.go` — the decoder. Turns `pgoutput` binary messages into target
  SQL: caches `RelationMessage` by relation ID (column layout + key flags); INSERT →
  `INSERT … ON CONFLICT (id) DO UPDATE` (idempotent upsert); UPDATE →
  `UPDATE … WHERE <key>` skipping unchanged-TOAST (`'u'`) columns; DELETE →
  `DELETE … WHERE <key>`. Begin/Commit/Type/Origin/Truncate ignored. Values arrive as
  text (`proto_version '1'`) and are handed straight to pgx for type coercion. Key is
  read from relation column flags, so any single/multi-column PK would work.
- `internal/config/config.go` — loads the three DSNs + slot/publication names +
  `PG_DROP_SLOT_ON_EXIT`. `Load()` requires `PG_SOURCE_DSN`; `RequireConsumer()` also
  requires the repl + target DSNs.
- `docker-compose.yml` — two `postgres:16` containers. Source overrides
  `wal_level=logical` (the default `replica` cannot decode rows; set as a launch flag
  to avoid a restart) plus `max_wal_senders`/`max_replication_slots`. Target is stock.

## Things that bite (see NARRATIVE §7 for the full list)

- **`wal_level=logical` is required on the source** and needs a restart — handled by
  compose `command:` flags, not a reload.
- **An abandoned slot retains WAL forever** and will fill the disk. Graceful shutdown
  (ctrl-c) drops it; `make slots` to inspect, `make drop-slot` to rescue.
- **Dropping an *active* slot fails** (SQLSTATE `55006`). The consumer closes the
  replication conn first, then `dropSlot` retries with backoff while the walsender
  releases asynchronously.
- **`go run prog & kill $!` does NOT kill the program** — `go run` is a wrapper; the
  compiled child (holding the slot) outlives it. Use ctrl-c, or `go build` + signal
  the binary.
- **Replica identity keys UPDATE/DELETE.** `orders` has a PK so the key ships with
  every change. A keyless table needs `REPLICA IDENTITY FULL` or UPDATE/DELETE errors
  while INSERTs still flow (confusing half-working state).
- **Set `PG_DROP_SLOT_ON_EXIT=false`** to keep the slot and resume from its stored LSN
  across restarts (real CDC behavior); default `true` drops it as a demo convenience.


  produce a specification for a python web app with a 'stert demo' that runs 'make up', then 'make consumer', then 'make producer'. include a 'stop demo' button that cleanly stops all the demo services and confirms that there are no running processes from the demo.  After all services are up and running, display a dynamic side-by-side display of the producer db table on the left and the consumer db table on the right.