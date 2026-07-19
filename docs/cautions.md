---
title: Create a simple documentation workflow and publication process
date: 2026-07-19 16:30
author: Keith Hazelton and Fable 5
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
