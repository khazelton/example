# PostgreSQL WAL Table-Replication Demo — Full Narrative

A start-to-finish account of what this demo is, why it works, and exactly what
happens when you run it. It doubles as a guided tour of PostgreSQL logical
decoding — change-data capture (CDC) — for anyone who has never touched a
replication slot.

This narrative covers the **Go CDC demo** — the producer, consumer, replication
slot, and apply loop. For the **browser console** that drives it (Start/Stop,
the live sync badge, the query panels, the logs window), see the companion
[`WEBAPP_NARRATIVE.md`](./WEBAPP_NARRATIVE.md).

---

## 1. The idea in one paragraph

PostgreSQL writes every change to a **Write-Ahead Log (WAL)** before touching the
actual data files — that is how it survives crashes. Normally the WAL is an
internal implementation detail. But Postgres also exposes **logical decoding**: a
client can connect as a replica, stream the WAL, and have it decoded into a
logical change stream — the actual INSERTs, UPDATEs, and DELETEs, row by row. This
demo uses that to **replicate a table between two separate databases**. A producer
changes an `orders` table on a **source** database; a consumer streams the
source's WAL, decodes each row change, and replays it onto a duplicate `orders`
table in a **target** database. The target copy is assembled entirely from the
log — nothing writes to it directly.

That is change-data capture in miniature: **Postgres' WAL as the source of truth,
a replication slot as a resumable cursor, and a decoder turning log records into
SQL** — the same machinery behind Debezium and Postgres' own native logical
replication. Here the apply side is hand-rolled in Go so every step is visible.

---

## 2. The cast

| Piece | What it is | Why it exists |
|-------|-----------|---------------|
| **Source Postgres** (`wal_level=logical`, port 5433) | The database being replicated *from*. | Holds the real `orders` table and decodes its WAL logically. |
| **Target Postgres** (plain, port 5434) | The database being replicated *to*. | Holds the duplicate `orders` table; an ordinary Postgres — it needs no logical decoding of its own. |
| **Producer** (`cmd/producer`) | A long-running Go program against the source. | Creates `orders`, then loops random INSERT/UPDATE/DELETE every ~2s. |
| **Consumer** (`cmd/consumer`) | A long-running Go program. | Opens a slot on the source, streams + decodes the WAL, and applies each change to the target. Cleans up the slot on shutdown. |
| **Publication** (`wal_demo_pub`) | A Postgres object naming what to replicate. | `pgoutput` requires a publication; we make one `FOR ALL TABLES`. |
| **Replication slot** (`wal_demo_slot`) | A server-side cursor + WAL retainer. | Remembers how far the consumer has read, and pins WAL so changes are not recycled before the consumer sees them. |
| **`internal/config`** | Env loader. | Three DSNs: source SQL, source replication, target SQL. |

Three connection strings matter:

- **`PG_SOURCE_DSN`** — ordinary SQL on the source. The producer writes through it;
  the consumer uses it to create the publication/slot and to drop the slot.
- **`PG_SOURCE_REPL_DSN`** — a **replication** connection on the source
  (`replication=database` in the query string). A different wire-protocol mode; the
  consumer's streaming connection uses it. Re-using the ordinary DSN here fails — a
  frequent first stumble.
- **`PG_TARGET_DSN`** — ordinary SQL on the target. The consumer runs its decoded
  INSERT/UPDATE/DELETE here.

---

## 3. Setting the stage — two Postgres instances

`docker-compose.yml` launches **two** `postgres:16` containers.

The **source** overrides server settings via command flags, because some of them
**cannot be changed without a restart**:

```yaml
command:
  - postgres
  - -c
  - wal_level=logical        # decode WAL into a logical stream (needs restart)
  - -c
  - max_wal_senders=10       # allow replication/streaming connections
  - -c
  - max_replication_slots=10 # allow logical slots
  - -c
  - wal_sender_timeout=60s   # drop a silent consumer after 60s
```

The default image ships `wal_level=replica`, which is **not enough** for logical
decoding — the first quiet trap. Setting it as a launch flag sidesteps the
restart dance.

The **target** is a stock Postgres with no special flags: it only ever receives
ordinary SQL from the consumer. The two run on host ports **5433** (source) and
**5434** (target); 5432 is left free for any existing local Postgres.

The official image auto-generates a `pg_hba.conf` that already includes a
`host replication ...` line, so — unlike a hand-rolled Postgres — we do **not**
need to add a replication auth rule ourselves.

---

## 4. The producer's job — changing a real table

`make producer` runs `cmd/producer`, against the source only. Step by step:

1. **Load config** and connect a `pgxpool` over `PG_SOURCE_DSN`.
2. **Ensure schema** — `CREATE TABLE IF NOT EXISTS orders (id BIGSERIAL PRIMARY
   KEY, total_cents INT, status TEXT, created_at TIMESTAMPTZ DEFAULT now())`, then
   `ALTER TABLE orders REPLICA IDENTITY DEFAULT`. The primary key *is* the replica
   identity — remember that, it is what lets updates and deletes replicate (§7).
3. **Loop every ~2s**, picking a random action:
   - **50% INSERT** a new order with a random amount and status.
   - **30% UPDATE** a random existing row's `total_cents` and `status`.
   - **20% DELETE** a random existing row.
   - UPDATE/DELETE fall back to INSERT when the table is empty, so the demo always
     makes forward progress.
4. Each change is an ordinary committed transaction — and so produces WAL records
   that the consumer will decode.
5. **Signal-aware**: ctrl-c cancels the context and the loop exits cleanly.

So the source `orders` table is in constant, realistic motion — exactly what a
CDC pipeline has to keep up with.

---

## 5. The consumer's job — rebuilding the table from the log

`cmd/consumer` is where the interesting machinery lives. It runs in two stages:
**setup**, then **streaming + applying**.

### 5.1 Setup

1. **Signal context.** `signal.NotifyContext(... SIGINT, SIGTERM)` gives every
   operation a context canceled the moment you press ctrl-c. The shutdown story
   hangs off this.
2. **Target schema** (`PG_TARGET_DSN`) — `CREATE TABLE IF NOT EXISTS orders (...)`
   with `id BIGINT PRIMARY KEY` (plain BIGINT, not serial — the id value arrives
   from replication, it is not generated here).
3. **Publication** on the source (`PG_SOURCE_DSN`) — `CREATE PUBLICATION
   wal_demo_pub FOR ALL TABLES`. Idempotent: SQLSTATE `42710` (duplicate_object) is
   swallowed. `FOR ALL TABLES` also covers tables created *later*, so the consumer
   can start before the producer has created `orders`.
4. **Slot** on the source — check `pg_replication_slots`, and if absent
   `pg_create_logical_replication_slot('wal_demo_slot', 'pgoutput')`. **The instant
   this slot exists, Postgres begins retaining WAL on its behalf** — the source of
   the demo's main footgun (§7).

### 5.2 Streaming (replication `PG_SOURCE_REPL_DSN`)

5. **Open a raw `pgconn`** over the replication DSN — a single connection in
   replication-protocol mode, not a pool.
6. **`IDENTIFY_SYSTEM`** returns the system ID, timeline, and current WAL position;
   we start from there.
7. **`START_REPLICATION`** on the slot with two `pgoutput` plugin arguments:

   ```
   proto_version '1'
   publication_names 'wal_demo_pub'
   ```

8. **The receive loop.** From here the consumer turns the crank:

   - Every ~10s (or when asked) it sends a **StandbyStatusUpdate** reporting the
     LSN it has confirmed. Mandatory: it tells the server "I'm alive and consumed
     up to here", which keeps the connection from being killed at
     `wal_sender_timeout` and lets the server release WAL the consumer no longer
     needs.
   - It `ReceiveMessage` with a deadline equal to the next status time, so the loop
     wakes to send keepalives even when idle. A deadline timeout is normal.
   - Each `CopyData` frame is dispatched by its first byte: a
     **PrimaryKeepaliveMessage** (track the server's WAL end; reply if asked) or an
     **XLogData** payload — the actual decoded WAL, handed to the applier.

### 5.3 Applying — `apply.go`

`pgoutput` does not send SQL; it sends compact binary messages. The applier
(`cmd/consumer/apply.go`) turns them back into SQL against the target:

- **RelationMessage** — sent once per table before its first row change. It carries
  the table's namespace, name, **column layout**, and which columns are part of the
  **key** (flag bit `1`). The applier **caches it by relation ID**; every later row
  message references that ID instead of repeating the schema.
- **InsertMessage** — carries a full new tuple (values only, aligned to the cached
  relation's columns). The applier builds
  `INSERT INTO orders (...) VALUES (...) ON CONFLICT (id) DO UPDATE SET ...` — an
  upsert, so a re-applied insert is harmless (idempotent).
- **UpdateMessage** — carries the new tuple, plus the old key if the key changed.
  The applier builds `UPDATE orders SET <non-key cols> WHERE id = <key>`. Columns
  marked `'u'` (unchanged TOAST, not shipped) are skipped from the SET list.
- **DeleteMessage** — carries the old key tuple. The applier builds
  `DELETE FROM orders WHERE id = <key>`.
- **Begin/Commit/Type/Origin/Truncate** — ignored; nothing to mirror for this demo.

Values arrive in **text format** (`proto_version '1'`): each column is `'n'` (null),
`'t'` (text), `'u'` (unchanged TOAST — skip), or `'b'` (binary). The applier passes
text straight to `pgx`, and Postgres' input functions coerce it into the target
column's type. The key is identified purely from the relation's column flags, so
the same code would replicate any single- or multi-column primary key.

Watching it run, the producer's `UPDATE id=4` on the source surfaces moments later
on the consumer as:

```
applied UPDATE orders id=4
```

…and `make diff` reports `IN SYNC ✓`.

---

## 6. Shutting down cleanly

Press ctrl-c (or `kill -TERM`). Because of the signal context:

1. The blocking `ReceiveMessage` is canceled; the loop sees `ctx.Err()` set and
   returns `nil` (a clean stop, not a fatal error).
2. Cleanup runs on a **fresh** 10-second context.
3. We **close the replication connection first**. A slot stays *active* while a
   walsender holds it, and you cannot drop an active slot. Closing the stream
   releases it — though Postgres does so **asynchronously**, a beat later.
4. If `PG_DROP_SLOT_ON_EXIT` is true (default), we **drop the slot**, retrying on
   SQLSTATE `55006` (object_in_use) with a short backoff until the walsender has
   actually let go. This is the difference between a tidy demo and a slot that
   silently retains WAL after every run.

Set `PG_DROP_SLOT_ON_EXIT=false` and the opposite is true on purpose: the slot
survives, and the next consumer **resumes from the slot's stored LSN** rather than
from "now" — replaying anything the producer changed while it was away. That is the
real change-data-capture behaviour; dropping the slot is a demo convenience.

---

## 7. The traps worth knowing

1. **Port already allocated.** Two instances plus any local Postgres → we map host
   ports 5433 (source) and 5434 (target), leaving 5432 free.

2. **`wal_level` must be `logical`** on the source. The image default `replica`
   silently can't decode row changes. → Set as a launch flag (no restart dance).
   The target needs none of this.

3. **Replica identity keys UPDATE/DELETE.** `pgoutput` can only ship the *key* of
   an updated/deleted row if the table has a replica identity. A primary key
   provides one automatically; a table without one needs `REPLICA IDENTITY FULL`,
   or UPDATE/DELETE replication errors out while INSERTs still flow — a confusing
   half-working state.

4. **A slot does not back-fill.** It streams only WAL written *after* it was
   created — it does **not** copy rows that already existed. Start the consumer
   before the producer (so the slot is capturing from empty), or the first rows
   are missed and `make diff` shows them as out of sync. A production CDC pipeline
   pairs the slot with an **initial snapshot** (`COPY` the table once, then stream
   from the snapshot's LSN); this demo skips the snapshot for simplicity.

5. **A slot retains WAL forever if abandoned.** An orphaned slot pins WAL and will
   eventually fill the disk — the single most dangerous gotcha in production. →
   Graceful shutdown drops it; `make slots` inspects; `make drop-slot` rescues.

6. **`go run prog & kill $!` does not kill the program.** `go run` is a *wrapper*;
   killing it leaves the compiled binary (and its walsender, and its hold on the
   slot) alive. → ctrl-c the foreground process, or `go build -o bin/...` and
   signal the binary's own PID. Recovery from a stuck slot: terminate the backend,
   then drop the slot.

7. **Dropping an active slot fails.** Close the stream first; expect async release;
   retry on `55006`. → The consumer's `dropSlot` does exactly this.

8. **Three different DSNs.** The source replication connection needs
   `replication=database`; the two ordinary ones must not have it. Keep them as
   separate env vars, never share one.

---

## 8. End-to-end, in order

```
make up            # source (wal_level=logical) + target boot; healthchecks wait
make consumer      # ensures target orders; ensures publication + slot on source;
                   #   slot now retains WAL; IDENTIFY_SYSTEM -> START_REPLICATION;
                   #   enters receive loop (target still empty)
make producer      # CREATE orders on source; then every ~2s a random
                   #   INSERT / UPDATE / DELETE -> each hits the source WAL
   → consumer decodes each pgoutput message and applies it to the target:
       applied INSERT orders id=1
       applied UPDATE orders id=1
       applied DELETE orders id=2 ...
make show          # source and target orders tables side by side
make diff          # IN SYNC ✓
ctrl-c producer    # stop changing the source
ctrl-c consumer    # signal ctx cancels loop; close stream; drop slot; exit clean
make down          # stop both (volumes kept; `make clean` wipes them)
```

That is the life of a replicated table: changed on the source, written to its WAL,
retained by a slot, streamed and decoded by the consumer, and reconstructed
row-for-row on a second, independent database.

---

## 9. Where this leads

The demo is intentionally tiny, but the shape is exactly what real change-data
capture looks like. Add an **initial snapshot** so pre-existing rows are copied
before streaming; keep the slot instead of dropping it for restart-safe,
resumable delivery; track the confirmed LSN durably for at-least-once semantics;
and swap "apply to a second Postgres" for "publish to Kafka / call a webhook /
update a search index". What you have then is the core of a CDC interface
service — Postgres' WAL as the durable source of truth, a slot as the resumable
cursor, and a decoder turning log records into a stream of events.

- - -
