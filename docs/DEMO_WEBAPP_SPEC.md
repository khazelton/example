# Specification — WAL Demo Control Web App

A small Python web app that drives the PostgreSQL logical-WAL CDC demo from a
browser: one button starts the whole pipeline, one button stops it cleanly, and
while it runs the page shows the **source** `orders` table (left) and the
**target** `orders` table (right) updating live, side by side.

This document is the build spec. It does not change the Go demo or the Makefile;
the web app shells out to the existing `make` targets and reads the two databases
directly.

---

## 1. Goals

1. **Start demo** — one click brings the pipeline up in the correct order:
   `make up` → `make consumer` → `make producer`.
2. **Stop demo** — one click stops every demo service *cleanly* (consumer drops
   its replication slot), tears down the containers, and **proves** nothing demo
   related is still running.
3. **Live side-by-side view** — once the pipeline is up, the page polls both
   databases and renders source `orders` (left) and target `orders` (right),
   refreshing without a manual reload, with an IN SYNC / OUT OF SYNC indicator.

Non-goals: editing rows from the UI, auth, multi-user, persistence of demo
history, production hardening. This is a local operator console for one demo on
one machine.

---

## 2. Why the ordering and shutdown rules matter

The web app must respect the demo's known footguns (see `docs/NARRATIVE.md` §7).
These drive the spec, so they are stated up front:

- **Consumer before producer.** A replication slot does not back-fill; it only
  streams WAL written after it exists. The consumer creates the slot, so it must
  be fully streaming before the producer makes its first change — otherwise early
  rows are missed and the tables never converge.
- **`go run` is a wrapper.** `make consumer` → `make` → `go run` → a *separately
  compiled* child binary. Killing the wrapper leaves the real process (holding the
  walsender + slot) alive. The app MUST start each long-running service in its own
  **process group / session** and signal the whole group, never a single PID.
- **The consumer must shut down gracefully**, not be hard-killed, so it closes the
  replication stream and drops the slot. An orphaned slot pins WAL on the source
  forever. Send **SIGINT** (equivalent to ctrl-c) and wait for clean exit; only
  escalate to SIGKILL on timeout.
- **Stop is not done until verified.** After stopping, confirm: no `wal_demo_*`
  containers, no demo Go processes, and (best effort) no leftover replication slot.

---

## 3. Tech stack

| Concern | Choice | Notes |
|--------|--------|-------|
| Language | Python 3.11+ | |
| Web framework | **FastAPI** + Uvicorn | async; clean SSE/WebSocket support |
| Live updates | **Server-Sent Events (SSE)** | one-way server→browser stream fits a read-only live view; simpler than WebSocket |
| DB driver | **psycopg 3** (`psycopg[binary]`) | direct reads of source (5433) + target (5434) |
| Process control | stdlib `subprocess` + `os` (`setsid`/`killpg`) | process-group lifecycle |
| Frontend | server-rendered HTML + vanilla JS | no build step; one `index.html`, a little JS for the SSE subscription |
| Templating | Jinja2 (shipped with FastAPI optional extras) | initial page only |

Rationale: zero front-end toolchain, single `uvicorn` process, everything in the
standard library except FastAPI/psycopg. SSE chosen over WebSocket because data
flow is server→client only.

---

## 4. Architecture

```
 browser ──HTTP──▶ FastAPI app ──subprocess(setsid)──▶ make up / consumer / producer
    ▲   │                  │
    │   └──SSE /events──────┤ polls both DBs every ~1s
    │                       └──psycopg──▶ source:5433  target:5434
    └─── live tables + status badge
```

Single FastAPI process. A **DemoManager** singleton owns all mutable state:
the child process handles, the current lifecycle phase, and the last error. The
SSE endpoint and the control endpoints all read/write that one object under an
`asyncio.Lock` so Start/Stop can't interleave.

### 4.1 Demo lifecycle state machine

```
IDLE ──start──▶ STARTING_DB ──▶ STARTING_CONSUMER ──▶ STARTING_PRODUCER ──▶ RUNNING
  ▲                                                                            │
  │                                                                          stop
  └────────────── STOPPED ◀── VERIFYING ◀── STOPPING ◀───────────────────────┘
                     │
                  (on any failure) ──▶ ERROR  (message surfaced to UI)
```

- `start` is rejected unless state is `IDLE`, `STOPPED`, or `ERROR`.
- `stop` is accepted from any state and is **idempotent** — safe to call when
  already stopped (it just re-runs verification).
- Each transition streams a status event to the browser so the Start button can
  show progress (“starting databases…”, “waiting for slot…”, “streaming”).

### 4.2 Process ownership

- `make up` is run **synchronously and waited on** (it blocks on the healthchecks
  itself via `make wait`). Capture exit code; non-zero → `ERROR`.
- `make consumer` and `make producer` are **long-running**. Each is launched with
  `subprocess.Popen([...], start_new_session=True)` so it becomes a process-group
  leader. Store the `Popen` handle and its `pgid` (`os.getpgid(p.pid)`).
- Stdout/stderr of each is redirected to a per-service log file under a run dir
  (e.g. `./.demo-run/consumer.log`) and also tailed into the status stream for
  display/debugging.

### 4.3 "Consumer is ready" gate

Do not start the producer on a fixed sleep. Gate on the slot actually being
**active**. After launching the consumer, poll the source:

```sql
SELECT active FROM pg_replication_slots WHERE slot_name = 'wal_demo_slot';
```

Proceed to the producer once this returns `active = true` (slot exists and a
walsender holds it). Time out after ~30s → `ERROR` with the consumer log tail.
This is the programmatic equivalent of "watch the consumer say `streaming …`".

---

## 5. HTTP API

| Method | Path | Purpose | Response |
|-------|------|---------|----------|
| `GET` | `/` | Serve the console page | HTML |
| `POST` | `/api/start` | Begin the start sequence (returns immediately; progress via SSE) | `{state, message}` |
| `POST` | `/api/stop` | Stop everything, tear down, verify | `{state, verification}` (see §7) |
| `GET` | `/api/status` | Current state snapshot (for initial load / reconnically) | `{state, message, since}` |
| `GET` | `/api/tables` | One-shot fetch of both tables | `{source: [...], target: [...], in_sync, counts}` |
| `GET` | `/events` | **SSE** stream of `status` and `tables` events | `text/event-stream` |

`POST /api/start` kicks off the sequence as an `asyncio` background task and
returns `202`-style immediately with the initial `STARTING_DB` state; the client
follows progress on `/events`. Concurrent `start` while not idle → `409`.

### 5.1 SSE event types on `/events`

- `event: status` — `{state, message, logs?: [...]}` whenever the phase changes
  or a notable log line appears.
- `event: tables` — `{source, target, in_sync, source_count, target_count, ts}`
  emitted every poll interval **while `RUNNING`** (and once on entering it).

The server runs a single background poll loop (interval configurable, default
1000 ms) that queries both DBs and fans the result out to all connected SSE
clients. When not `RUNNING`, the loop idles (no DB hits) and emits only status.

---

## 6. Reading the two tables

For each tick the poll loop runs, against source (5433) and target (5434):

```sql
SELECT id, total_cents, status, created_at
FROM orders
ORDER BY id;
```

If the `orders` table does not exist yet (producer hasn't created it on the
source, or consumer hasn't created it on the target), treat as an **empty result**
rather than an error and show "no rows yet". Connections are short-lived per tick
or pooled; either is fine at 1 Hz.

**In-sync check** mirrors `make diff`: compare the `(id, total_cents, status)`
projection of both ordered result sets (ignore `created_at` formatting). Equal →
`in_sync = true`. The badge reads **IN SYNC ✓** / **OUT OF SYNC ✗**; transient
out-of-sync during heavy producer activity is normal and expected.

DSNs/ports come from the same `.env` the Makefile uses (default source
`localhost:5433`, target `localhost:5434`, db `waldemo`, user/pass `postgres`).
The app loads `.env` so it stays consistent with the demo.

---

## 7. Stop & verification (the important part)

`POST /api/stop` performs, in order:

1. **Stop the producer** — send `SIGINT` to its process group
   (`os.killpg(pgid, signal.SIGINT)`); wait up to ~5s; escalate to `SIGKILL` on
   timeout. (Producer holds no slot, so order vs consumer is not critical, but
   stopping writes first makes the final state quiescent.)
2. **Stop the consumer gracefully** — send `SIGINT` to its process group; wait up
   to ~15s for clean exit. The consumer's own shutdown path closes the replication
   stream and (default `PG_DROP_SLOT_ON_EXIT=true`) drops the slot. Only on
   timeout escalate to `SIGKILL` — and flag in the response that the slot may be
   orphaned.
3. **Tear down containers** — run `make down` synchronously (keeps volumes;
   `make clean` is offered separately, see §9).
4. **Verify** and return a structured report. The demo is considered stopped only
   if all checks pass:

| Check | How | Pass condition |
|-------|-----|----------------|
| No demo containers | `docker ps -a --filter name=wal_demo --format '{{.Names}}'` | empty |
| No consumer/producer processes | scan for the launched pgids **and** a fallback `pgrep -f 'cmd/(consumer|producer)\|exe/(consumer\|producer)'` | none found |
| Process handles reaped | `Popen.poll()` is not None for both | both exited |
| No leftover slot (best effort) | if source still reachable: `SELECT count(*) FROM pg_replication_slots WHERE slot_name='wal_demo_slot'` | `0` (or "n/a — source down", which is also fine since the slot dies with the container) |

The fallback process scan exists precisely because of the `go run` wrapper
gotcha: even though the app tracks pgids, it double-checks by pattern so a stray
orphaned child binary cannot hide. Response shape:

```json
{
  "state": "STOPPED",
  "verification": {
    "ok": true,
    "containers": [],
    "processes": [],
    "slot_present": false,
    "warnings": []
  }
}
```

`ok: false` with populated `processes`/`containers` and a `warnings` list (e.g.
"consumer required SIGKILL; slot may be orphaned, run `make drop-slot`") when any
check fails. The UI surfaces this verbatim — the Stop button is not "done" until
`ok: true`.

On app shutdown (SIGINT to uvicorn) the same stop routine runs so quitting the
server never leaves the demo running.

---

## 8. Frontend

Single page, server-rendered shell + vanilla JS:

- **Header**: title, a state badge (color-coded: grey IDLE, amber STARTING/STOPPING,
  green RUNNING, red ERROR), and the IN SYNC / OUT OF SYNC indicator when running.
- **Controls**: **Start demo** and **Stop demo** buttons. Start is disabled unless
  state ∈ {IDLE, STOPPED, ERROR}; Stop is disabled only in {IDLE}. During
  transitions both show a spinner and the current phase message.
- **Side-by-side tables**: two columns — left **SOURCE (5433)**, right
  **TARGET (5434)** — each an HTML table of `id | total_cents | status | created_at`,
  re-rendered on every `tables` SSE event. Show row counts per side. Optionally
  highlight rows present on one side but not the other (visualizes replication lag).
- **Log/status strip**: a small scrolling area showing the latest status messages
  and tailed consumer/producer log lines, useful when something errors.

JS responsibilities: open `EventSource('/events')`; on `status` update the badge +
buttons; on `tables` re-render both tables and the sync badge; POST to
`/api/start` and `/api/stop` on button clicks; reflect returned verification on
stop. Reconnect the EventSource automatically on drop and re-sync via
`/api/status`.

---

## 9. Configuration

Read from `.env` (same file the Makefile loads) plus a few app-only settings:

| Var | Default | Meaning |
|-----|---------|---------|
| `PG_SOURCE_DSN` / host+port | `localhost:5433/waldemo` | source reads |
| `PG_TARGET_DSN` / host+port | `localhost:5434/waldemo` | target reads |
| `PG_SLOT` | `wal_demo_slot` | slot name for the readiness gate + verify |
| `DEMO_POLL_INTERVAL_MS` | `1000` | table refresh cadence |
| `DEMO_CONSUMER_READY_TIMEOUT_S` | `30` | slot-active gate timeout |
| `DEMO_GRACEFUL_STOP_TIMEOUT_S` | `15` | consumer SIGINT wait before SIGKILL |
| `DEMO_MAKE_DIR` | repo root | cwd for `make` invocations |
| `DEMO_INCLUDE_CLEAN` | `false` | if true, Stop offers `make clean` (wipe volumes) |

The app must run with its working directory at (or pointed via `DEMO_MAKE_DIR` to)
the repo root so `make` and `docker compose` resolve correctly, and it requires
`docker`, `docker compose`, `make`, and `go` on `PATH` — surface a clear error on
startup if any are missing.

---

## 10. Suggested project layout

```
webapp/
  app/
    main.py            # FastAPI app, routes, SSE
    manager.py         # DemoManager: state machine, process lifecycle, verify
    db.py              # psycopg reads of source + target, in_sync compare
    config.py          # env loading (reuses .env)
    templates/index.html
    static/app.js
  pyproject.toml       # fastapi, uvicorn, psycopg[binary], jinja2
  README.md            # "uvicorn app.main:app" + open localhost:8000
```

A `make webapp` target (added to the existing Makefile) that runs
`uvicorn app.main:app --reload --port 8000` would keep entry consistent with the
rest of the demo, but is optional.

---

## 11. Edge cases & error handling

- **Start while containers already up** (left over from a CLI run): `make up` is
  idempotent; the readiness gate still applies. If a stale slot exists, the
  consumer reuses it — acceptable.
- **Slot never goes active within timeout** → `ERROR`, show consumer log tail
  (common cause: `wal_level` not logical, or repl DSN missing `replication=database`).
- **Producer dies but consumer lives** (or vice versa): the poll loop keeps
  running; status reflects which child exited (`Popen.poll()` non-None). Offer Stop.
- **Stop when nothing is running**: idempotent; runs `make down` + verification,
  returns `ok: true` with empty lists.
- **Docker not running**: `make up` fails fast; map to `ERROR` with the stderr.
- **SIGKILL fallback used on consumer**: include a warning instructing
  `make drop-slot`, and have verification check for the orphaned slot explicitly.
- **Multiple browser tabs**: all share one DemoManager; SSE fans out to all; Start/
  Stop guarded by the asyncio lock so a double click is a no-op `409`, not a race.

---

## 12. Acceptance criteria

1. Clicking **Start demo** brings up both Postgres containers, then the consumer,
   then the producer, in that order, gating the producer on the slot being active —
   verifiable by the tables converging to IN SYNC with no missed early rows.
2. While running, both tables update on screen at the configured interval without a
   manual refresh, with a correct IN SYNC / OUT OF SYNC badge.
3. Clicking **Stop demo** results in: producer and consumer stopped (consumer via
   graceful SIGINT so the slot is dropped), containers removed, and a verification
   report with `ok: true` and empty `containers`/`processes` — i.e. the app proves
   no demo processes remain. If anything lingers, `ok: false` names exactly what.
4. Quitting the web server (ctrl-c) also tears the demo down — no orphans.
5. No changes required to the Go code or existing Make targets; the app only shells
   out to them and reads the two databases.
```
