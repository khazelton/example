# WAL Demo Console (Web App) — Full Narrative

As of June 11: Relaunch with python -m app (from webapp/, venv active)
  whenever you want another run. Note the Stop button now also shuts the console
  itself down (§6), so a relaunch is needed after every stop.

A start-to-finish account of the **browser console** that drives the PostgreSQL
WAL replication demo. It is the companion to [`NARRATIVE.md`](./NARRATIVE.md),
which describes the Go CDC demo itself (producer, consumer, slot, apply loop).
This document covers only the web app: what it is, what each piece does, and
exactly what happens when you click a button.

The app **owns no replication logic of its own**. It shells out to the same
`make` targets you would run by hand and reads the two databases over ordinary
SQL — nothing more. If the Go demo is the engine, this is the dashboard.

---

## 1. The idea in one paragraph

Running the demo by hand means juggling three terminals in the right order
(`make up`, then `make consumer`, then `make producer`) and remembering the
footguns — a slot that does not back-fill, an orphaned slot that pins WAL, a
`go run` wrapper whose child outlives it. The web app wraps all of that behind
**one Start button and one Stop button**. Start brings up the databases, launches
the consumer, *waits for its replication slot to actually go active*, then
launches the producer. Stop tears it all down gracefully and **verifies** nothing
was left behind. While it runs you can snapshot both `orders` tables on demand,
watch the live **IN SYNC / OUT OF SYNC** badge, and simulate a listener outage
with Pause. A separate pop-out window streams the raw producer/consumer console
logs.

---

## 2. The cast

| Piece | What it is | Why it exists |
|-------|-----------|---------------|
| **FastAPI app** (`app/main.py`) | The HTTP server (uvicorn, port 8000). | Serves the page, the JSON APIs, and the SSE event stream. |
| **`DemoManager`** (`app/manager.py`) | A state machine + process supervisor. | Owns the demo lifecycle: starts/stops the `make` targets, gates on slot-active, verifies a clean teardown. |
| **DB reader** (`app/db.py`) | Best-effort `psycopg` reads of both DBs. | Powers the live sync badge (full-table compare) and the on-demand query snapshot. |
| **Config** (`app/config.py`) | Loads the repo `.env` + `DEMO_*` knobs. | Keeps DSNs/slot names identical to the Makefile; locates the repo root so `make` runs in the right place. |
| **Main page** (`templates/index.html`, `static/app.js`) | The console UI. | Controls, badges, and the producer/listener query panels. |
| **Logs window** (`templates/logs.html`, `static/logs.js`) | A standalone pop-out. | Streams the producer + consumer console logs, newest line on top. |

The app reuses the **same three DSNs** as the Go demo (`PG_SOURCE_DSN`,
`PG_SOURCE_REPL_DSN`, `PG_TARGET_DSN`) by loading the repo-root `.env`. It only
ever opens *ordinary* SQL connections itself (source + target) — the replication
connection belongs to the Go consumer it launches.

---

## 3. Running it

```bash
cd webapp
python3 -m venv .venv && source .venv/bin/activate
pip install -e .
python -m app            # or: wal-demo-console   (host/port via DEMO_HOST/DEMO_PORT)
# open http://localhost:8000
```

Requirements are the demo's own: `docker`, `docker compose`, `make`, and `go` on
`PATH`, run from a checkout where `../Makefile` and `../docker-compose.yml` exist.
Stopping the server (ctrl-c) also tears the demo down, so you never leak a slot by
quitting. The reverse is true too: clicking **Stop demo** in the browser shuts the
console *server* down once teardown is verified (§6), so the process exits on its
own and you relaunch for the next run.

---

## 4. The page

### 4.1 Header — state at a glance

Two badges:

- **State badge** — the manager's current state: `IDLE`, `STARTING_DB`,
  `STARTING_CONSUMER`, `STARTING_PRODUCER`, `RUNNING`, `STOPPING`, `VERIFYING`,
  `STOPPED`, or `ERROR`.
- **Sync badge** — only meaningful while running: **IN SYNC ✓** or
  **OUT OF SYNC ✗**, computed from a *full-table* compare of `(id, total_cents,
  status)` (the same comparison as `make diff`, ignoring `created_at`).

### 4.2 Controls

| Control | What it does |
|---------|--------------|
| **▶ Start demo** | Runs the full bring-up sequence (§5). Enabled only from `IDLE`/`STOPPED`/`ERROR`. |
| **■ Stop demo** | Graceful teardown + verification, then the console shuts *itself* down (§6). |
| **⏸ Pause listener / ▶ Resume listener** | Freezes/wakes the consumer to simulate a listener outage (§7). Enabled only while `RUNNING`. |
| **Start fresh (wipe data)** | A checkbox: when set, Start runs `make clean` first, so the target is rebuilt from an *empty* database — entirely from the WAL stream. |
| **⟳ Query tables (newest 10)** | Snapshots both tables on demand (§4.3). Always enabled. |

A phase message next to the controls echoes the manager's live status line
(`starting databases (make up)…`, `waiting for replication slot to go active…`,
`running — streaming changes`, …). On stop, a status strip shows the verification
result.

### 4.3 The query panels — producer left, listener right

Each click of **⟳ Query tables** calls `GET /api/query`, which runs

```sql
SELECT * FROM orders ORDER BY created_at DESC, id DESC LIMIT 10
```

against **both** databases and returns the newest 10 rows of each, newest→oldest —
the same ordering as the live full read behind the sync badge, so the panels and
the badge never disagree. The results render under the controls in two panels:

- **PRODUCER** (left) — the **source** table, port 5433, where the producer writes.
- **LISTENER** (right) — the **target** table, port 5434, the WAL-replicated copy.

A row present on one side but not the other is highlighted, so a replication lag
(e.g. while paused) is visible at a glance. The panel auto-runs once on page load
so it is never empty.

> The main window deliberately carries **no console-log output** — that lives in
> the separate logs window (§4.4). The query panels and the sync badge are the
> main window's whole story.

### 4.4 The logs window (`/logs`)

A standalone page that subscribes to the same `/events` SSE stream but renders
**only** the console logs — **producer** pane on the left, **consumer** pane on
the right, white text on the dark panel, **newest line on top**. It reconnects on
its own if the stream drops. Open it directly at `http://localhost:8000/logs`
(e.g. in its own window beside the console). It is purely a viewer; it has no
controls and cannot affect the demo.

---

## 5. Start — the bring-up sequence

`POST /api/start?wipe=<bool>` kicks off `DemoManager.start`, which runs the heavy
work in a background task (so the SSE stream keeps flowing) and walks these
states:

1. **`STARTING_DB`** — optional `make clean` (if *wipe*), then `make up`. `make up`
   blocks on the containers' healthchecks, so when it returns both Postgres
   instances are accepting connections.
2. **`STARTING_CONSUMER`** — launch `make consumer` as its **own process group**,
   then **gate on the slot going active**: poll `pg_replication_slots.active` for
   `wal_demo_slot` until true (or the consumer exits, or
   `DEMO_CONSUMER_READY_TIMEOUT_S` elapses). This replaces a fixed sleep and
   enforces the demo's cardinal rule — *the consumer must be streaming before the
   producer writes, because a slot does not back-fill*.
3. **`STARTING_PRODUCER`** — launch `make producer` (also its own group); a brief
   check confirms it did not immediately die.
4. **`RUNNING`** — "streaming changes". The SSE poll loop now reads both tables
   every `DEMO_POLL_INTERVAL_MS` and pushes the sync badge + log tails.

If any step fails the manager transitions to **`ERROR`** with the failing step's
message and a tail of that service's log.

**Why process groups?** Each service is launched with `start_new_session=True`,
making the child a process-group leader. `make consumer` is really `go run
./cmd/consumer`, a *wrapper* whose compiled child holds the replication slot.
Signalling the whole group — not just the wrapper — is what guarantees the real
binary (and its slot) dies on stop. This is the web-app counterpart to the
`go run prog & kill $!` trap in `NARRATIVE.md` §7.

---

## 6. Stop — graceful teardown + verification

`POST /api/stop` is idempotent and orders the teardown to avoid leaks:

1. If a start is still in flight, **cancel it** and kill any in-flight `make`.
2. **`STOPPING`** — SIGINT the **producer** group first (stop new writes), then
   SIGINT the **consumer** group *gracefully* so it drops its slot. Each waits up
   to its timeout (`DEMO_PRODUCER_STOP_TIMEOUT_S`, `DEMO_GRACEFUL_STOP_TIMEOUT_S`)
   before escalating to SIGKILL — and a forced consumer kill is flagged, since it
   may orphan the slot.
3. Run `make down` (or `make clean` if `DEMO_INCLUDE_CLEAN`) to remove containers.
4. **`VERIFYING`** — prove a clean exit: no `wal_demo_*` containers, no stray
   `consumer`/`producer` processes (a `pgrep` fallback catches the go-run orphan),
   and **no leftover replication slot** on the source. Anything amiss becomes a
   warning.
5. **`STOPPED`** — "stopped" or "stopped with warnings". The per-run log files
   (`.demo-run/{consumer,producer}.log`) are erased — the services are gone, so the
   only handles were the children's inherited fds, now closed. The verification
   result (`ok` + warnings + container/process/slot findings) is returned and shown
   in the status strip.
6. **The console exits.** Once the verification response has flushed, `/api/stop`
   schedules a SIGINT to the console's own PID (~1s later), driving the same clean
   shutdown as a terminal ctrl-c: SSE streams unblock, connections drain, lifespan
   teardown runs (and no-ops, since the demo is already `STOPPED`). The browser's
   event stream drops and the server process is gone — relaunch with `python -m app`
   for the next run.

Liveness in steps 2 and 4 is judged on the whole **process group**, never on the
`make` wrapper alone: `make consumer` is `go run …`, whose wrapper exits the instant
it forwards SIGINT while the compiled binary (holding the slot) lives on in the same
group. Polling the wrapper would report a clean stop while that child is orphaned —
exactly the `go run` footgun. `killpg(pgid, 0)` is used as the liveness probe.

This verification is the web app's reason to exist beyond convenience: it turns
"I think the demo stopped" into a checked fact, surfacing exactly the orphaned
slot that `NARRATIVE.md` §7 warns will silently fill the disk.

---

## 7. Pause / Resume — the listener-outage demo

**⏸ Pause listener** sends **SIGSTOP** to the consumer group, freezing it without
killing it. The replication slot stays alive and **keeps retaining WAL** while the
producer writes on, so the target falls behind: the sync badge flips to
**OUT OF SYNC ✗** and the LISTENER panel visibly lags the PRODUCER panel. Nothing
is lost. **▶ Resume listener** sends **SIGCONT**; the consumer wakes and drains
the buffered WAL, and the two tables converge back to **IN SYNC ✓**.

This is the interactive illustration of the slot's core promise — *a durable,
resumable cursor* — and of why an abandoned slot is dangerous: the very mechanism
that lets a paused listener catch up is the one that pins WAL forever if the
listener never comes back.

---

## 8. How it talks to the browser — routes & SSE

| Route | Method | Purpose |
|-------|--------|---------|
| `/` | GET | The main console page. |
| `/logs` | GET | The standalone logs window. |
| `/api/start` | POST | Begin the bring-up (`?wipe=true` to wipe first). |
| `/api/stop` | POST | Graceful teardown + verification. |
| `/api/pause` / `/api/resume` | POST | Freeze / wake the consumer. |
| `/api/status` | GET | Current manager snapshot (used on SSE reconnect). |
| `/api/tables` | GET | Full read of both tables (`ORDER BY created_at DESC, id DESC`). Drives the live sync badge. |
| `/api/query` | GET | Newest-10 snapshot of both tables (`ORDER BY created_at DESC, id DESC LIMIT 10`). Drives the query panels. |
| `/events` | GET | Server-Sent Events stream. |

The **`/events`** stream is the live wire. It emits:

- **`status`** events on every state/message change — the snapshot drives the
  badges, the enabled/disabled buttons, the phase line, and (on stop) the
  verification strip.
- **`tables`** events while `RUNNING` (every poll interval) — a full read of both
  tables that drives the **sync badge**, with the producer/consumer **log tails**
  embedded for the logs window.

The browser reconnects automatically, re-fetching `/api/status` to re-sync state
after a drop. Note the division of labour: the **sync badge** is *streamed* (live,
full-table), while the **query panels** are *pulled on demand* (newest-10, only
when you click). One tells you continuously *whether* the tables agree; the other
lets you inspect *what* they contain at a chosen moment.

---

## 9. Configuration

All settings come from the repo-root `.env` (shared with the Makefile, so DSNs and
slot/publication names never drift) plus app-only `DEMO_*` knobs:

| Variable | Default | Meaning |
|----------|---------|---------|
| `DEMO_POLL_INTERVAL_MS` | `1000` | How often the SSE loop reads the tables while running. |
| `DEMO_CONSUMER_READY_TIMEOUT_S` | `30` | How long Start waits for the slot to go active before failing. |
| `DEMO_GRACEFUL_STOP_TIMEOUT_S` | `15` | Grace period before the consumer is SIGKILLed. |
| `DEMO_PRODUCER_STOP_TIMEOUT_S` | `5` | Grace period before the producer is SIGKILLed. |
| `DEMO_INCLUDE_CLEAN` | `false` | Use `make clean` (wipe volumes) instead of `make down` on stop. |
| `DEMO_MAKE_DIR` | auto | Override the repo root where `make` runs (else found by walking up to the `Makefile`). |
| `DEMO_HOST` / `DEMO_PORT` | `127.0.0.1` / `8000` | Where uvicorn binds. |

---

## 10. What it is and isn't

It **is** a thin, honest control surface: every action maps to a `make` target or
a read-only query, the start order enforces the slot-before-producer rule, and
stop is not trusted until verified. It **is not** a reimplementation of the demo —
there is no replication code here, and it writes nothing to either `orders` table.
For the machinery it drives — logical decoding, `pgoutput`, the apply loop, and
the gotchas it so carefully sequences around — read [`NARRATIVE.md`](./NARRATIVE.md).
