# WAL Demo Console (web app)

Browser console for the PostgreSQL logical-WAL CDC demo. One button starts the
whole pipeline (`make up` → `make consumer` → `make producer`), one button stops
it cleanly and proves no demo processes remain. While it runs, a live **IN SYNC /
OUT OF SYNC** badge tracks the two tables, and the **⟳ Query tables** button
snapshots the newest 10 rows of each on demand — the **source** (producer, left)
beside the **target** copy (listener, right). A separate `/logs` window streams
the raw producer/consumer console output. See `../docs/WEBAPP_NARRATIVE.md` for
the full walkthrough and `../docs/DEMO_WEBAPP_SPEC.md` for the specification.

The app only shells out to the existing `make` targets and reads the two
databases — it changes nothing in the Go demo.

## Requirements

- Python 3.11+
- `docker`, `docker compose`, `make`, `go` on `PATH` (the demo's requirements)
- Run from a checkout where `../Makefile` and `../docker-compose.yml` exist

## Install & run

```bash
cd webapp
python3 -m venv .venv && source .venv/bin/activate
pip install -e .
python -m app            # or: wal-demo-console   (host/port via DEMO_HOST/DEMO_PORT)
# open http://localhost:8000
```

Config comes from the repo-root `.env` (same file the Makefile loads) plus the
optional `DEMO_*` knobs documented in the spec (poll interval, timeouts,
`DEMO_INCLUDE_CLEAN`, `DEMO_MAKE_DIR`).

## How it works

- **Start** runs `make up` (blocks on healthchecks), launches the consumer, waits
  for its replication slot to go **active** (not a fixed sleep — a slot does not
  back-fill, so the producer must not write first), then launches the producer.
- Each service runs in its own **process group** (`start_new_session=True`), so
  the whole tree is signalled — not just the `go run` wrapper, whose compiled
  child would otherwise be orphaned holding the slot.
- **Stop** sends SIGINT to the producer, then to the consumer (graceful, so it
  drops its slot), runs `make down`, then **verifies**: no `wal_demo_*`
  containers, no stray consumer/producer processes, and no leftover slot. The
  result (`ok: true/false` + warnings) is shown in the status strip under the
  controls. SIGKILL is only used as a timeout fallback, and is flagged.
- **Pause/Resume listener** SIGSTOPs/SIGCONTs the consumer to simulate a listener
  outage: the slot keeps the WAL while the producer writes on, so the target lags
  (OUT OF SYNC) until you resume and it drains the backlog.
- Stopping the server (ctrl-c) also tears the demo down.

## Layout

```
app/
  main.py      FastAPI routes + SSE + shared poll loop
  manager.py   DemoManager: state machine, process lifecycle, verification
  db.py        psycopg reads of source + target, in_sync compare
  config.py    env loading (reuses repo .env)
  templates/index.html   main console (controls + query panels)
  templates/logs.html    standalone producer/consumer logs window (/logs)
  static/app.js, static/logs.js, static/style.css
```
