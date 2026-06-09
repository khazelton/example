# postgres-wal-demo

Demonstrates PostgreSQL **logical WAL messages**: a producer emits custom
messages into the write-ahead log with `pg_logical_emit_message`, and a consumer
reads them off a logical replication slot (`pgoutput` plugin) and prints them —
without those messages ever touching a table.

Go port of the [logical WAL message demo](https://github.com/YashKumarVerma/postgres-wal-demo),
restructured with a shared config package, graceful shutdown, and a Makefile.

## How it works

```
producer ──INSERT order──┐
         ──emit message──┤ pg_logical_emit_message(false, "wal_demo", {json})
                         ▼
                    Postgres WAL  (wal_level = logical)
                         │
        logical slot (pgoutput, messages 'true')
                         ▼
consumer ── decode ── filter prefix "wal_demo" ── print payload + LSN
```

The custom message is **non-transactional** (`transactional=false`): it hits the
WAL immediately, decoupled from any surrounding transaction commit.

## Components

| Path | Role |
|------|------|
| `cmd/producer` | Creates `orders`, inserts a row, emits one logical message. |
| `cmd/consumer` | Ensures publication + slot, streams replication, prints matching messages. Graceful shutdown drops the slot. |
| `internal/config` | Loads env (both DSNs required). |
| `docker-compose.yml` | Postgres 16 with `wal_level=logical`, raised senders/slots. |

## Requirements

- Go 1.22+
- Docker (for the bundled Postgres)

## Quick start

```bash
make up          # start postgres (wal_level=logical), wait until healthy
make consumer    # terminal 1 — starts listening
make producer    # terminal 2 — inserts an order + emits a message
# consumer prints: received logical message lsn=... payload=map[event:order_created ...]
# ctrl-c the consumer → graceful shutdown, slot dropped
```

`make up` copies `.env.example` → `.env` on first run. The demo uses host port
**5433** (5432 left free for any existing local Postgres).

## Configuration

All via environment (see `.env.example`):

| Var | Default | Notes |
|-----|---------|-------|
| `PG_DSN` | — (required) | Normal SQL connection. |
| `PG_REPL_DSN` | — (required) | Replication connection — **must** include `replication=database`. |
| `PG_MESSAGE_PREFIX` | `wal_demo` | Prefix the consumer filters on. |
| `PG_SLOT` | `wal_demo_slot` | Logical replication slot name. |
| `PG_PUBLICATION` | `wal_demo_pub` | Publication name. |
| `PG_DROP_SLOT_ON_EXIT` | `true` | Consumer drops the slot on clean shutdown. Set `false` to resume from the slot's LSN across restarts. |

## Make targets

```
make help        # list all targets
make up / down   # start / stop postgres (down keeps the volume)
make clean       # stop + delete data volume
make consumer    # run consumer
make producer    # run producer once
make slots       # list replication slots
make drop-slot   # force-drop the slot if a consumer died uncleanly
make psql        # psql shell in the container
```

## Gotchas worth knowing

- **`wal_level=logical` needs a restart**, not a reload — handled here via the
  compose `command:` flags.
- **`messages 'true'`** must be passed to `START_REPLICATION`, or custom logical
  messages are silently dropped while table changes still flow.
- **The replication DSN is distinct** from the app DSN and needs
  `replication=database`.
- **A slot retains WAL.** An abandoned slot (consumer died without cleanup) makes
  Postgres keep WAL forever and eventually fill the disk. Graceful shutdown drops
  it; otherwise `make drop-slot`. Check with `make slots`.
- **The connecting role needs the `REPLICATION` attribute** (superuser `postgres`
  has it here).
