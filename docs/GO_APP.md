# Go WAL CDC app

The core demo: a producer and consumer (plus two Postgres instances) that
replicate a table source→target over PostgreSQL logical WAL. This is the engine
the [web console](../webapp/README.md) drives.

Demonstrates **change-data capture (CDC) over PostgreSQL logical WAL**: a producer
drives a real `orders` table on a **source** database, and a consumer streams the
source's write-ahead log off a logical replication slot, decodes the
`pgoutput` INSERT/UPDATE/DELETE messages, and replays them onto a duplicate
`orders` table in a **separate target** database — keeping the two in sync.

The target copy is built entirely from the WAL stream. No application ever writes
to it directly; every row there arrived as a decoded log record.

## How it works

```
            SOURCE db (5433, wal_level=logical)          TARGET db (5434)
            ┌─────────────────────────────┐              ┌──────────────┐
producer ──▶│ orders  (INSERT/UPDATE/DEL) │              │ orders (copy)│
            │        │                     │              └──────▲───────┘
            │        ▼                     │                     │ apply SQL
            │      WAL ──▶ logical slot ───┼──► consumer ────────┘
            │            (pgoutput)        │   decode pgoutput
            └─────────────────────────────┘   relation/insert/update/delete
```

1. **producer** makes a random `INSERT` / `UPDATE` / `DELETE` on `orders` every
   ~2s. Each change lands in the source WAL.
2. **consumer** holds a logical replication slot on the source, receives the
   decoded `pgoutput` messages, and translates each one back into SQL it runs
   against the target — `INSERT` (upsert), `UPDATE … WHERE id`, `DELETE … WHERE id`.
3. Rows are keyed by the table's **primary key** (its replica identity), so
   updates and deletes target the right row on the copy.

This is exactly the shape of Debezium / native logical replication — here the
"apply" side is hand-rolled in Go so you can see the decoding happen. For the
full walkthrough see [`NARRATIVE.md`](./NARRATIVE.md).

## Components

| Path | Role |
|------|------|
| `cmd/producer` | Creates `orders` on the source, then loops random INSERT/UPDATE/DELETE. |
| `cmd/consumer` | Ensures publication + slot on source, ensures target `orders`, streams + decodes WAL, applies to target. Graceful shutdown drops the slot. |
| `cmd/consumer/apply.go` | Decodes `pgoutput` relation/insert/update/delete and builds the target SQL. |
| `internal/config` | Loads env (source DSN, source replication DSN, target DSN). |
| `docker-compose.yml` | Two Postgres 16 instances: source (logical) + target (plain). |

## Requirements

- Go 1.22+
- Docker (for the bundled Postgres pair)

## Quick start

Order matters: **start the consumer first** so the slot is capturing before the
producer makes any change. (A slot only streams WAL written after it was created
— it does not back-fill rows that already existed. See gotcha 6.)

```bash
make up          # start source + target postgres, wait until both healthy
make consumer    # terminal 1 — creates slot, starts streaming (empty so far)
make producer    # terminal 2 — starts changing orders on the source
make show        # terminal 3 — print both orders tables side by side
make diff        # terminal 3 — IN SYNC ✓ when target matches source
# ctrl-c the producer to stop changing; ctrl-c the consumer → slot dropped
```

The demo uses host ports **5433** (source) and **5434** (target); 5432 is left
free for any existing local Postgres.

## Configuration

All via environment (see `../.env.example`):

| Var | Default | Notes |
|-----|---------|-------|
| `PG_SOURCE_DSN` | — (required) | Normal SQL on the source. Producer writes; consumer manages slot. |
| `PG_SOURCE_REPL_DSN` | — (consumer) | Source **replication** connection — must include `replication=database`. |
| `PG_TARGET_DSN` | — (consumer) | Normal SQL on the target — where the copy is applied. |
| `PG_SLOT` | `wal_demo_slot` | Logical replication slot name (on source). |
| `PG_PUBLICATION` | `wal_demo_pub` | Publication name (on source). |
| `PG_DROP_SLOT_ON_EXIT` | `true` | Consumer drops the slot on clean shutdown. Set `false` to resume from the slot's LSN across restarts. |

## Make targets

```
make help        # list all targets
make up / down   # start / stop both postgres (down keeps volumes)
make clean       # stop + delete both data volumes
make consumer    # run consumer (stream source WAL -> apply to target)
make producer    # run producer (continuous random INSERT/UPDATE/DELETE)
make show        # print source and target orders tables side by side
make diff        # report IN SYNC / OUT OF SYNC between the two tables
make slots       # list replication slots on the source
make drop-slot   # force-drop the slot if a consumer died uncleanly
make psql-src    # psql shell on the source
make psql-dst    # psql shell on the target
```

## Gotchas worth knowing

- **`wal_level=logical` needs a restart**, not a reload — handled here via the
  compose `command:` flags on the source.
- **The replication DSN is distinct** from the app DSN and needs
  `replication=database`.
- **Replica identity keys updates/deletes.** `orders` has a primary key, so
  `pgoutput` ships the key with every UPDATE/DELETE and the consumer can target
  the right row. A table with no primary key needs `REPLICA IDENTITY FULL`, or
  UPDATE/DELETE replication errors.
- **A slot retains WAL.** An abandoned slot (consumer died without cleanup) makes
  Postgres keep WAL forever and eventually fill the disk. Graceful shutdown drops
  it; otherwise `make drop-slot`. Check with `make slots`.
- **`go run prog & kill $!` does not kill the program** — `go run` is a wrapper;
  the compiled child (and its walsender holding the slot) outlives it. Use
  ctrl-c, or `go build` then signal the binary.
- **A slot does not back-fill.** It streams only changes written *after* it was
  created. Start the consumer before the producer, or the first rows are missed —
  a real CDC system pairs the slot with an initial table snapshot, which this
  demo skips for simplicity.
- **Two different DSNs.** The replication connection needs `replication=database`;
  the ordinary one must not have it. Keep them as separate env vars.
