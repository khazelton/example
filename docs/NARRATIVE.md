# PostgreSQL WAL Message Demo — Full Narrative

A start-to-finish account of what this demo is, why it works, and exactly what
happens when you run it. It doubles as a guided tour of PostgreSQL logical
decoding for anyone who has never touched a replication slot.

---

## 1. The idea in one paragraph

PostgreSQL writes every change to a **Write-Ahead Log (WAL)** before touching the
actual data files — that is how it survives crashes. Normally the WAL is an
internal implementation detail. But Postgres also exposes a feature called
**logical decoding**: a client can connect as a replica, stream the WAL, and have
it decoded into a logical change stream (inserts, updates, deletes — and custom
messages). This demo uses the most minimal slice of that feature: it injects a
**custom message** straight into the WAL with `pg_logical_emit_message`, then
reads it back out from a logical replication slot. The message never lands in a
table — it is a pure WAL-borne signal, decoded and printed by a separate process.

That is the whole trick: **Postgres as a durable, ordered message bus**, using the
same machinery that powers replication and change-data-capture tools like
Debezium.

---

## 2. The cast

| Piece | What it is | Why it exists |
|-------|-----------|---------------|
| **Postgres** (`wal_level=logical`) | The database, configured to decode WAL logically. | Without `logical`, the WAL only carries enough to recover/replicate physically — not enough to reconstruct logical messages. |
| **Producer** (`cmd/producer`) | A short-lived Go program. | Inserts an order row *and* emits a custom WAL message, then exits. |
| **Consumer** (`cmd/consumer`) | A long-running Go program. | Opens a replication slot, streams the WAL, filters for our message prefix, prints the payload, and cleans up on shutdown. |
| **Publication** (`wal_demo_pub`) | A Postgres object naming what to replicate. | `pgoutput` requires a publication; we make one `FOR ALL TABLES`. |
| **Replication slot** (`wal_demo_slot`) | A server-side bookmark + WAL retainer. | Remembers how far the consumer has read, and pins WAL so it is not recycled before the consumer sees it. |
| **`internal/config`** | Env loader. | Both DSNs are required; everything else has a default. |

Two distinct connection strings matter:

- **`PG_DSN`** — an ordinary SQL connection. The producer uses it to insert and
  emit; the consumer uses it to create the publication/slot and to drop the slot.
- **`PG_REPL_DSN`** — a **replication** connection (`replication=database` in the
  query string). This is a different wire protocol mode; the consumer's streaming
  connection uses it. Re-using the ordinary DSN here fails — a frequent first
  stumble.

---

## 3. Setting the stage — Postgres configuration

`docker-compose.yml` launches `postgres:16` and overrides server settings via
command flags, because some of them **cannot be changed without a restart**:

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

The default Postgres image ships `wal_level=replica`, which is **not enough** for
logical decoding — the first quiet trap. Setting it in `postgresql.conf` would
also require a restart; doing it as a launch flag sidesteps that entirely.

The official image auto-generates a `pg_hba.conf` that already includes a
`host replication ...` line for the configured auth method, so — unlike a
hand-rolled Postgres — we do **not** need to add a replication auth rule
ourselves. (On a bare install, a missing `host replication` line is a classic
"works for SQL, fails for streaming" bug.)

The host port is **5433** (mapped to the container's 5432). During development we
hit `Bind for 0.0.0.0:5432 failed: port is already allocated` because another
local Postgres container owned 5432 — so the demo deliberately steps aside to
5433.

---

## 4. The producer's job — putting a message into the WAL

Running `make producer` executes `cmd/producer`. Step by step:

1. **Load config.** Both DSNs must be present or it exits immediately.
2. **Connect** a `pgxpool` over the ordinary `PG_DSN`.
3. **Ensure schema** — `CREATE TABLE IF NOT EXISTS orders (...)`. The table is
   almost incidental: it gives us a real transactional change to sit next to the
   message, and a place for an `order_id`.
4. **Insert** one row: `INSERT INTO orders (total_cents) VALUES ($1) RETURNING id`.
   This is an ordinary committed change — it produces its own WAL records too.
5. **Build a JSON payload**: `{order_id, event:"order_created", sent_at}`.
6. **Emit the message**:

   ```sql
   SELECT pg_logical_emit_message(false, 'wal_demo', '{...json...}')
   ```

   The first argument, `transactional`, is **`false`**. That is a deliberate
   choice with real consequences:

   - `false` → the message is written to the WAL **immediately**, independent of
     any surrounding transaction. Even if the caller later rolled back, the
     message would still have been emitted.
   - `true` → the message would be tied to the current transaction and only become
     visible to decoders **on commit** (and vanish on rollback).

   For a fire-and-forget signal, non-transactional is the natural pick. If you
   wanted "emit this *only if* the order really commits", you would flip it to
   `true` and wrap the insert + emit in one transaction.

7. **Exit.** The producer is one-shot. It is now signal-aware: a `ctrl-c` during a
   hung connect or query cancels the context and exits cleanly rather than
   blocking on a dead socket.

At this point a small, prefixed blob is sitting in the WAL, waiting for someone to
stream it.

---

## 5. The consumer's job — reading the WAL stream

`cmd/consumer` is where the interesting machinery lives. It runs in two stages:
**setup over a normal connection**, then **streaming over a replication
connection**.

### 5.1 Setup (ordinary `PG_DSN`)

1. **Signal context.** `signal.NotifyContext(... SIGINT, SIGTERM)` gives every
   operation a context that is canceled the moment you press ctrl-c. The whole
   shutdown story hangs off this.
2. **Ensure the publication** — `CREATE PUBLICATION wal_demo_pub FOR ALL TABLES`.
   If it already exists, Postgres returns SQLSTATE `42710` (duplicate_object),
   which we swallow to make the call idempotent. `pgoutput` will not stream
   without a publication, even though our actual payload is a custom message and
   not table data.
3. **Ensure the slot** — first `SELECT EXISTS(... pg_replication_slots ...)`; if
   absent, `pg_create_logical_replication_slot('wal_demo_slot', 'pgoutput')`.
   Creating an existing slot is an error, so we check first. **The instant this
   slot exists, Postgres begins retaining WAL on its behalf** — remember that, it
   is the source of the demo's main footgun (§7).

### 5.2 Streaming (replication `PG_REPL_DSN`)

4. **Open a raw `pgconn`** over the replication DSN. This is not a pool — it is a
   single connection in replication protocol mode.
5. **`IDENTIFY_SYSTEM`** — returns the system ID, timeline, and the server's
   current WAL position (`XLogPos`). We use that position as our starting LSN.
6. **`START_REPLICATION`** on the slot, with three `pgoutput` plugin arguments:

   ```
   proto_version '1'
   publication_names 'wal_demo_pub'
   messages 'true'
   ```

   `messages 'true'` is the single most overlookable line in the whole project.
   Without it, `pgoutput` streams table changes but **silently omits logical
   messages** — the producer would emit, the consumer would run, and *nothing*
   would print, with no error to explain why.

7. **The receive loop.** From here the consumer just turns the crank:

   - Every ~10s (or when asked), it sends a **StandbyStatusUpdate** reporting the
     LSN it has confirmed. This is mandatory: it tells the server "I'm alive and
     I've consumed up to here", which (a) keeps the connection from being killed
     at `wal_sender_timeout`, and (b) lets the server release WAL the consumer no
     longer needs.
   - It `ReceiveMessage` with a deadline equal to the next status time, so the
     loop wakes up to send keepalives even when no data arrives. A deadline
     timeout is normal, not an error — it just loops.
   - Each `CopyData` frame is dispatched by its first byte:
     - **`PrimaryKeepaliveMessage`** — the server's "still there?" ping. If its
       *reply-requested* flag is set, we force an immediate status update. We also
       track the server's WAL end so our reported LSN keeps up during idle periods.
     - **`XLogData`** — actual WAL payload. We `pglogrepl.Parse` it; if it decodes
       to a `LogicalDecodingMessage` whose prefix matches `wal_demo`, we
       JSON-decode the content and print it with its LSN. Anything else (a table
       change, a different prefix) is ignored.

So the message the producer planted surfaces here as:

```
received logical message lsn=0/19911D0 payload=map[event:order_created order_id:3 sent_at:...]
```

The LSN is the message's exact address in the WAL — proof it travelled through the
log, not around it.

---

## 6. Shutting down cleanly

Press ctrl-c (or `kill -TERM`). Because of the signal context:

1. The blocking `ReceiveMessage` is canceled; the loop notices `ctx.Err()` is set
   and returns `nil` (a clean stop, not a fatal error).
2. Cleanup runs on a **fresh** 10-second context — the signal context is already
   canceled, but we still have work to do.
3. We **close the replication connection first**. A slot stays marked *active*
   while a walsender holds it, and you cannot drop an active slot. Closing the
   stream releases it — though Postgres does so **asynchronously**, a beat later.
4. If `PG_DROP_SLOT_ON_EXIT` is true (default), we **drop the slot**, retrying on
   SQLSTATE `55006` (object_in_use) with a short backoff until the walsender has
   actually let go. This is the difference between a tidy demo and a slot that
   silently retains WAL after every run.

Observed shutdown, verbatim:

```
2026/.. received logical message lsn=0/19911D0 payload=map[event:order_created order_id:3 ...]
2026/.. dropped replication slot wal_demo_slot
2026/.. shutdown complete
```

Set `PG_DROP_SLOT_ON_EXIT=false` and the opposite is true on purpose: the slot
survives, and the next consumer **resumes from the slot's stored LSN** rather than
from "now" — replaying anything emitted while it was away. That is the real
change-data-capture behaviour; dropping the slot is a demo convenience.

---

## 7. The traps we actually tripped (and how to avoid them)

These are not hypothetical — they bit during development:

1. **Port already allocated.** Another local Postgres held 5432. → Moved the host
   mapping to 5433.

2. **`wal_level` must be `logical`.** The image default `replica` silently can't
   decode messages. → Set as a launch flag (no restart dance).

3. **`messages 'true'` is mandatory.** Omit it and custom messages vanish with no
   error. → Always pass it to `START_REPLICATION` for `pgoutput`.

4. **A slot retains WAL forever if abandoned.** An orphaned slot pins WAL and will
   eventually fill the disk — the single most dangerous gotcha in production. →
   Graceful shutdown drops it; `make slots` inspects; `make drop-slot` rescues.

5. **`go run prog & kill $!` does not kill the program.** `go run` is a *wrapper*;
   killing it leaves the compiled binary (and its walsender, and its hold on the
   slot) alive. Our first shutdown test "failed" entirely because of this — the
   *next* consumer then couldn't `START_REPLICATION` (`55006: slot is active`),
   and the zombie kept printing. → Build the binary and signal *its* PID
   (`go build -o bin/consumer && ./bin/consumer`). Recovery if you hit a stuck
   slot: terminate the backend, then drop the slot.

6. **Dropping an active slot fails.** Close the stream first; expect async release;
   retry on `55006`. → The consumer's `dropSlot` does exactly this.

7. **Two different DSNs.** The replication connection needs
   `replication=database`; the ordinary one must not have it. → Keep them as
   separate env vars, never share one.

---

## 8. End-to-end, in order

```
make up            # postgres:16 boots with wal_level=logical, healthcheck waits
make consumer      # ensures publication + slot; slot now retains WAL;
                   #   IDENTIFY_SYSTEM → START_REPLICATION (messages 'true');
                   #   enters receive loop, sending standby status updates
make producer      # CREATE orders if absent; INSERT one row;
                   #   pg_logical_emit_message(false, 'wal_demo', {json}); exit
   → consumer prints: received logical message lsn=... payload=map[...]
ctrl-c consumer    # signal ctx cancels loop; close stream; drop slot; exit clean
make down          # stop + remove the container (volume kept; `make clean` wipes it)
```

That is the entire life of a single WAL-borne message: emitted into the log by one
process, retained by a slot, streamed and decoded by another, printed with its
exact log address, and the slot reclaimed on the way out.

---

## 9. Where this leads

The demo is intentionally tiny, but the shape is exactly what real change-data
capture looks like. Swap "print the payload" for "publish to Kafka / call a
webhook / update a search index", keep the slot instead of dropping it, add
restart-safe LSN tracking and at-least-once delivery semantics, and you have the
core of a CDC interface service — Postgres' WAL as the durable source of truth,
a slot as the resumable cursor, and a decoder turning log records into events.
```
