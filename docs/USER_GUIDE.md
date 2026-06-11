# User Guide — WAL Demo Web Console

The web console (`webapp/`) drives the PostgreSQL logical-WAL CDC demo from your
browser. One **Start** button brings the whole pipeline up, one **Stop** button
shuts it down cleanly and proves no demo processes remain, and while it runs the
source and target tables are shown side by side, updating live.

Under the hood a producer changes an `orders` table on a **source** database; a
consumer streams the source's write-ahead log, decodes the row changes, and
replays them onto a copy in a **target** database. The console only shells out to
the existing `make` targets and reads the two databases — it changes nothing in
the Go demo. For the full "why", read [`NARRATIVE.md`](NARRATIVE.md); for the web
app's design, see [`DEMO_WEBAPP_SPEC.md`](DEMO_WEBAPP_SPEC.md).

---

## 1. Prerequisites

| Tool | Why | Check |
|------|-----|-------|
| **Docker** + Docker Compose | runs the two Postgres instances | `docker ps` |
| **Go 1.22+** | the consumer + producer the console launches | `go version` |
| **make** | the console shells out to the `make` targets | `make --version` |
| **Python 3.11+** | runs the console itself | `python3 --version` |

Docker must be **running** before you start the demo. The demo uses host ports
**5433** (source) and **5434** (target); **5432** is left free for any local
Postgres. The console serves on **8000** by default.

### One-time setup

```bash
cd /Users/kh/devspace/fab1
make env        # copies .env.example -> .env (DSNs, slot/publication names)
```

The defaults in `.env` work out of the box — the console reads the same file. You
only edit it if you change ports or credentials.

---

## 2. Install

```bash
cd /Users/kh/devspace/fab1/webapp
python3 -m venv .venv
source .venv/bin/activate
pip install -e .          # or: uv pip install -e .
```

This installs FastAPI, uvicorn, psycopg, and python-dotenv into the venv and
registers the `wal-demo-console` entry point.

---

## 3. Launch the console

```bash
python -m app            # or: wal-demo-console
# open http://localhost:8000
```

Run it with the venv active, from the `webapp/` directory. It finds the repo root
automatically (walks up to the `Makefile`) so `make`/`docker compose` run in the
right place no matter where you started it.

> **Use `python -m app`, not `uvicorn app.main:app` directly.** The custom entry
> point makes a single ctrl-c shut the server down cleanly even with a browser tab
> holding the live stream open. Run plain uvicorn and you'd need a second ctrl-c to
> force-quit.

Host and port come from `DEMO_HOST` / `DEMO_PORT` (default `127.0.0.1:8000`).

---

## 4. Drive the demo

### Start

1. (Optional) Tick **Start fresh (wipe data)** before starting. This runs
   `make clean` first, wiping both data volumes so the target is built from an
   **empty** database, entirely from the WAL stream — the true from-scratch
   demonstration. Leave it **unchecked** to reuse whatever is already in the
   volumes (faster restart; data survives across runs). See "Fresh vs. reuse"
   below.
2. Click **▶ Start demo**. The status badge walks through
   `STARTING_DB → STARTING_CONSUMER → (waiting for slot) → STARTING_PRODUCER →
   RUNNING` (with a `wiping data volumes…` phase first if you ticked the box).
   Under the hood it runs `make up`, launches the consumer, **waits for the
   replication slot to go active**, then launches the producer.

> **Why the wait matters.** A replication slot does not back-fill — it streams only
> changes written *after* it was created, and the consumer is what creates the
> slot. Starting the producer first would miss those early rows and the tables
> would never fully agree. The console enforces consumer-before-producer for you;
> you never have to think about it.

### Watch

Once **RUNNING**, the page shows **SOURCE (5433)** on the left and **TARGET
(5434)** on the right, refreshing about once a second, with an **IN SYNC ✓ /
OUT OF SYNC ✗** badge. Brief `OUT OF SYNC` moments during a burst of changes are
normal — that's the replication lag you're here to watch — and it settles back to
`IN SYNC`.

- **⟳ Query tables** snapshots the newest 10 rows of each table on demand
  (`SELECT * FROM orders ORDER BY id DESC LIMIT 10` on both).
- **/logs** (a pop-out window at `http://localhost:8000/logs`) streams the raw
  producer and consumer console output if you want to see each decoded change.

### Pause / resume the listener

**Pause listener** freezes the consumer (a simulated listener outage). The slot
keeps the WAL on the source while the producer writes on, so the target lags and
the badge flips to **OUT OF SYNC**. **Resume listener** wakes it; it drains the
buffered WAL and catches back up to **IN SYNC**. This is the core CDC durability
guarantee, made visible.

### Stop

Click **■ Stop demo** when done. It stops the producer, stops the consumer
gracefully (so the slot is dropped), tears down the containers (`make down`,
keeping data volumes), and then **verifies** nothing is left running. The log
strip shows the result:

```
✓ verified: no demo processes remain
```

If anything lingered, it shows `⚠ stop completed with warnings:` and names exactly
what (a container, a stray process, or an orphaned slot) and how to fix it.

**Stop demo also terminates the console server itself** (about a second after the
result is shown), so a single click leaves nothing running — no demo, no web
server. Relaunch with `python -m app` for the next run. Quitting the server
directly (ctrl-c on the console) likewise tears the demo down first.

### Fresh vs. reuse (the "Start fresh" checkbox)

| | **Start fresh** ticked | Left unchecked |
|---|---|---|
| What it does | `make clean` first — wipes both data volumes | reuses the existing volumes |
| Tables start | empty; the target is rebuilt entirely from WAL | wherever the last run left them |
| Speed | slower (volumes recreated, ids restart near 1) | faster |
| Use when | you want the honest from-zero demonstration | you just want to watch it stream again |

Note: **Stop demo** keeps the data volumes; only **Start fresh** wipes them. So if
a previous run left the source and target already in sync, an un-ticked start will
simply *continue* from there.

---

## 5. What "working" looks like

- The status badge reaches **RUNNING** and the two tables fill in side by side.
- The **IN SYNC ✓** badge holds while changes settle; **Pause listener** makes it
  drift **OUT OF SYNC** and **Resume** brings it back.
- After **Stop demo**: `✓ verified: no demo processes remain` — no `wal_demo_*`
  containers, no leftover slot, no stray Go processes. The console checks all of
  this for you.

---

## 6. Configuration knobs

The console reads the repo-root `.env` (the same file the Makefile loads) plus a
few app-only `DEMO_*` settings:

| Variable | Default | Effect |
|---|---|---|
| `DEMO_HOST` / `DEMO_PORT` | `127.0.0.1` / `8000` | where the console serves |
| `DEMO_POLL_INTERVAL_MS` | `1000` | how often the live tables refresh |
| `DEMO_CONSUMER_READY_TIMEOUT_S` | `30` | how long to wait for the slot to go active before failing the start |
| `DEMO_GRACEFUL_STOP_TIMEOUT_S` | `15` | grace period for the consumer to drop its slot before SIGKILL |
| `DEMO_PRODUCER_STOP_TIMEOUT_S` | `5` | grace period for the producer to exit |
| `DEMO_INCLUDE_CLEAN` | `false` | include `make clean` in the verification sweep |
| `DEMO_MAKE_DIR` | auto-detected | override the repo root if the walk-up can't find the `Makefile` |

---

## 7. Troubleshooting

**The console won't start the demo / the start fails.**
Make sure Docker is running and you launched the console from the `webapp/`
checkout (so it can find `../Makefile`). The failing `make` output surfaces in the
page's log strip.

**`ModuleNotFoundError: No module named 'uvicorn'` on launch.**
The venv isn't active, so a system `python3` is being used. `source .venv/bin/activate`
(or run `.venv/bin/python -m app`) and try again.

**Status reaches STARTING_CONSUMER but the slot never goes active.**
Usually `wal_level` is not `logical` on the source (handled by this repo's
`docker-compose.yml` — make sure you're using it), or the replication DSN is
missing `replication=database`. Check `PG_SOURCE_REPL_DSN` in `.env`. The start
fails after `DEMO_CONSUMER_READY_TIMEOUT_S`.

**"port is already allocated" on start.**
Something is on 5433/5434 (Postgres) or 8000 (console). Stop it, or change the host
ports in `docker-compose.yml` + matching DSNs in `.env`, and `DEMO_PORT` for the
console.

**Stop reports warnings about a leftover slot or process.**
An abandoned slot retains WAL on the source forever and will eventually fill the
disk. The warning names what lingered; from the repo root you can inspect and
rescue manually:

```bash
make slots        # list slots; a stale one shows active = f
make drop-slot    # force-drop it
pgrep -fl 'producer|consumer'   # find stray binaries (incl. go-build cache paths)
```

**Two ctrl-c needed to quit the server.**
You launched plain `uvicorn app.main:app` instead of `python -m app`. Use the
entry point (§3) so a single ctrl-c drains the live stream and exits cleanly.
