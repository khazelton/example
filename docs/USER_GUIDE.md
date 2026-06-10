# User Guide — Running the PostgreSQL WAL CDC Demo

This guide walks you through running the demo two ways:

- **A — the command line** (`make` targets): the raw, transparent path. You watch
  the consumer decode WAL in your terminal.
- **B — the web console** (`webapp/`): one **Start** button brings the whole
  pipeline up, one **Stop** button shuts it down cleanly, and the browser shows
  the source and target tables side by side, updating live.

Both drive the same underlying demo: a producer changes an `orders` table on a
**source** database; a consumer streams the source's write-ahead log, decodes the
row changes, and replays them onto a copy in a **target** database. For the full
"why", read [`NARRATIVE.md`](NARRATIVE.md); for the web app's design, see
[`DEMO_WEBAPP_SPEC.md`](DEMO_WEBAPP_SPEC.md).

---

## 1. Prerequisites

| Tool | Why | Check |
|------|-----|-------|
| **Docker** + Docker Compose | runs the two Postgres instances | `docker ps` |
| **Go 1.22+** | builds/runs the producer + consumer | `go version` |
| **make** | the entry point for every action | `make --version` |
| **Python 3.11+** | only for path B (web console) | `python3 --version` |

Docker must be **running** before you start. The demo uses host ports **5433**
(source) and **5434** (target); **5432** is left free for any local Postgres.

### One-time setup

```bash
cd /Users/kh/devspace/fab1
make env        # copies .env.example -> .env (DSNs, slot/publication names)
```

The defaults in `.env` work out of the box. You only edit it if you change ports
or credentials.

---

## 2. The golden rule

> **Start the consumer before the producer.**

A replication slot does **not** back-fill — it streams only changes written
*after* it was created. The consumer is what creates the slot, so if the producer
writes first those early rows are missed and the two tables never fully agree.
Both paths below enforce this order (the web console even waits for the slot to go
active before launching the producer).

---

## 3. Path A — command line

You'll use a few terminals. Run everything from the repo root.

### Step 1 — start the databases

```bash
make up
```

Starts both Postgres containers and blocks until both healthchecks pass
(`postgres healthy (source + target)`).

### Step 2 — start the consumer (terminal 1)

```bash
make consumer
```

It ensures the publication + replication slot on the source, ensures the target
`orders` table, then begins streaming. It will sit quietly — the target is empty
until the producer makes changes. Leave it running.

### Step 3 — start the producer (terminal 2)

```bash
make producer
```

Every ~2 seconds it makes a random `INSERT` / `UPDATE` / `DELETE` on the source.
Back in terminal 1 you'll see the consumer apply each one:

```
applied INSERT orders id=1
applied UPDATE orders id=1
applied DELETE orders id=2
```

### Step 4 — watch them stay in sync (terminal 3)

```bash
make show     # prints both orders tables side by side
make diff     # IN SYNC ✓  when the target matches the source
```

Run `make diff` a few times while the producer runs — brief `OUT OF SYNC ✗`
moments during a burst of changes are normal; it settles back to `IN SYNC ✓`.

### Step 5 — shut down cleanly

Order matters here too:

```
# terminal 2: ctrl-c  -> stops the producer
# terminal 1: ctrl-c  -> consumer drops its replication slot, then exits
make down              # stop both containers (keeps data volumes)
```

**Press ctrl-c in the consumer terminal — do not kill it any other way.** The
graceful shutdown is what drops the slot; an abandoned slot retains WAL on the
source forever (see §6). `make clean` instead of `make down` also wipes the data
volumes.

---

## 4. Path B — web console

A browser UI that runs all of the above for you and shows the two tables live.

### Step 1 — install (one time)

```bash
cd /Users/kh/devspace/fab1/webapp
python3 -m venv .venv
source .venv/bin/activate
pip install -e .
```

### Step 2 — launch the console

```bash
uvicorn app.main:app --port 8000
# open http://localhost:8000
```

(Run it from the `webapp/` directory; it finds the repo root automatically and
reads the same `.env`.)

### Step 3 — drive the demo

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
   replication slot to go active**, then launches the producer — so the golden
   rule (§2) is enforced for you.
3. Once **RUNNING**, the page shows **SOURCE (5433)** on the left and **TARGET
   (5434)** on the right, refreshing about once a second, with an **IN SYNC ✓ /
   OUT OF SYNC ✗** badge. Rows that exist on only one side are highlighted —
   that's replication lag you can watch close in real time.
4. Click **■ Stop demo** when done. It stops the producer, stops the consumer
   gracefully (so the slot is dropped), tears down the containers, and then
   **verifies** nothing is left running. The log strip shows the result:

   ```
   ✓ verified: no demo processes remain
   ```

   If anything lingered, it shows `⚠ stop completed with warnings:` and names
   exactly what (a container, a stray process, or an orphaned slot) and how to fix
   it.

Quitting the server (ctrl-c on uvicorn) also tears the demo down — it won't leave
the demo running.

### Fresh vs. reuse (the "Start fresh" checkbox)

| | **Start fresh** ticked | Left unchecked |
|---|---|---|
| What it does | `make clean` first — wipes both data volumes | reuses the existing volumes |
| Tables start | empty; the target is rebuilt entirely from WAL | wherever the last run left them |
| Speed | slower (volumes recreated, ids restart near 1) | faster |
| Use when | you want the honest from-zero demonstration | you just want to watch it stream again |

Note: `make down` (and **Stop demo**) keep the data volumes; only **Start fresh**
or `make clean` wipe them. So if a previous run left the source and target already
in sync, an un-ticked start will simply *continue* from there.

### Which path should I use?

- **Command line** when you want to *see the mechanism* — the consumer printing
  each decoded change is the whole point of the demo.
- **Web console** when you want a clean **start / watch / stop** experience and a
  live visual of the two tables converging.

---

## 5. What "working" looks like

- The consumer logs `applied INSERT/UPDATE/DELETE orders id=N` as the producer runs.
- `make diff` (or the console badge) reports **IN SYNC ✓** when changes settle.
- `make slots` shows one slot, `active = t`, while the consumer is connected.
- After a clean stop: no `wal_demo_*` containers, no leftover slot, no stray Go
  processes. (The web console checks all of this for you.)

---

## 6. Troubleshooting

**`make diff` shows rows out of sync that never converge.**
You probably started the producer before the consumer, so the slot missed the
first rows (§2). Stop everything, `make clean` to wipe volumes, and start over
consumer-first. (The web console prevents this.)

**A consumer died without ctrl-c and now WAL is piling up.**
An abandoned slot retains WAL on the source forever and will eventually fill the
disk — the most dangerous gotcha. Inspect and rescue:

```bash
make slots        # list slots; a stale one shows active = f
make drop-slot    # force-drop it
```

**`make consumer` exits immediately / slot never goes active.**
Usually one of: `wal_level` not `logical` on the source (handled by compose flags
— make sure you're using this repo's `docker-compose.yml`), or the replication DSN
missing `replication=database`. Check `PG_SOURCE_REPL_DSN` in `.env`.

**"port is already allocated" on `make up`.**
Something is on 5433 or 5434. Stop it, or change the host ports in
`docker-compose.yml` and the matching DSNs in `.env`.

**I killed the consumer with `kill`/`go run … &` and it's still running.**
`go run` is a wrapper; killing it leaves the compiled child (holding the slot)
alive. Find and kill the whole tree, or just use ctrl-c next time:

```bash
pgrep -fl 'cmd/consumer|cmd/producer'   # find stray binaries
make drop-slot                          # then clean up the slot
```

**Web console won't start the demo.**
Make sure Docker is running and you launched uvicorn from a checkout where
`../Makefile` exists. Errors surface in the page's log strip with the failing
`make` output.

---

## 7. Command reference

```
make up          # start source + target postgres, wait until healthy
make consumer    # run consumer (stream source WAL -> apply to target)
make producer    # run producer (continuous random INSERT/UPDATE/DELETE)
make show        # print both orders tables side by side
make diff        # report IN SYNC / OUT OF SYNC
make slots       # list replication slots on the source
make drop-slot   # force-drop the slot (after an unclean consumer death)
make psql-src    # psql shell on the source
make psql-dst    # psql shell on the target
make down        # stop both containers (keeps data volumes)
make clean       # stop both and delete data volumes
make help        # list all targets
```

Web console: `uvicorn app.main:app --port 8000` from `webapp/`, then
`http://localhost:8000`.
