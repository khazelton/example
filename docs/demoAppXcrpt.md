=== demoAppXcrpt.md

```
kh@MacBookPro fab1 % ls -la
total 112
drwxr-xr-x@  16 kh  staff    512 Jun  9 19:50 .
drwxr-xr-x@ 126 kh  staff   4032 Jun  9 16:58 ..
-rw-r--r--@   1 kh  staff   6148 Jun  9 19:07 .DS_Store
-rw-r--r--@   1 kh  staff   1067 Jun  9 19:30 .env
-rw-r--r--@   1 kh  staff   1067 Jun  9 19:26 .env.example
drwxr-xr-x@  13 kh  staff    416 Jun  9 19:50 .git
-rw-r--r--@   1 kh  staff     41 Jun  9 19:40 .gitignore
drwxr-xr-x@   4 kh  staff    128 Jun  9 18:29 cmd
-rw-r--r--@   1 kh  staff   1248 Jun  9 19:26 docker-compose.yml
drwxr-xr-x@   3 kh  staff     96 Jun  9 19:36 docs
-rw-r--r--@   1 kh  staff    469 Jun  9 18:32 go.mod
-rw-r--r--@   1 kh  staff   2689 Jun  9 18:32 go.sum
drwxr-xr-x@   3 kh  staff     96 Jun  9 18:29 internal
-rw-r--r--@   1 kh  staff  11345 Jun  9 19:50 LICENSE
-rw-r--r--@   1 kh  staff   2769 Jun  9 19:26 Makefile
-rw-r--r--@   1 kh  staff   6452 Jun  9 19:50 README.md
kh@MacBookPro fab1 % code docs/NARRATIVE.md
kh@MacBookPro fab1 % pwd
/Users/kh/devspace/fab1
kh@MacBookPro fab1 % ls -ltr
total 72
drwxr-xr-x@ 3 kh  staff     96 Jun  9 18:29 internal
drwxr-xr-x@ 4 kh  staff    128 Jun  9 18:29 cmd
-rw-r--r--@ 1 kh  staff   2689 Jun  9 18:32 go.sum
-rw-r--r--@ 1 kh  staff    469 Jun  9 18:32 go.mod
-rw-r--r--@ 1 kh  staff   1248 Jun  9 19:26 docker-compose.yml
-rw-r--r--@ 1 kh  staff   2769 Jun  9 19:26 Makefile
drwxr-xr-x@ 3 kh  staff     96 Jun  9 19:36 docs
-rw-r--r--@ 1 kh  staff  11345 Jun  9 19:50 LICENSE
-rw-r--r--@ 1 kh  staff   6452 Jun  9 19:50 README.md
kh@MacBookPro fab1 % claude
╭─── Claude Code v2.1.161 ────────────────────────────────────────────────────────────────────────────────╮
│                                                    │ Tips for getting started                           │
│                 Welcome back Keith!                │ Run /init to create a CLAUDE.md file with instruc… │
╭─── Claude Code v2.1.161 ────────────────────────────────────────────────────────────────────────────────╮
│                                                    │ Tips for getting started                           │
│                 Welcome back Keith!                │ Run /init to create a CLAUDE.md file with instruc… │
│                                                    │ ────────────────────────────────────────────────── │
│                       ▐▛███▜▌                      │ What's new                                         │
│                      ▝▜█████▛▘                     │ `OTEL_RESOURCE_ATTRIBUTES` values are now include… │
│                        ▘▘ ▝▝                       │ `claude agents` rows now show `done/total` before… │
│   Opus 4.8 (1M context) with hi… · Claude Max ·    │ `/mcp` now collapses claude.ai connectors you've … │
│   kh@aktis.org's Organization                      │ /release-notes for more                            │
│                  ~/devspace/fab1                   │                                                    │
╰─────────────────────────────────────────────────────────────────────────────────────────────────────────╯

   Fable 5 is now available with the latest version of Claude Code! Run "claude update" to update to
   v2.1.170+
   Opus 4.8 is here! Now defaults to high effort · /effort xhigh for your hardest tasks

❯ /init

⏺ Bash(ls -la && echo "---FILES---" && git ls-files | head -100)
  ⎿  total 112
     drwxr-xr-x@  16 kh  staff    512 Jun  9 19:50 .
     drwxr-xr-x@ 126 kh  staff   4032 Jun  9 16:58 ..
     … +28 lines (ctrl+o to expand)

  Read 3 files (ctrl+o to expand)

⏺ No existing CLAUDE.md. Have enough. Writing it.

⏺ Write(CLAUDE.md)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 CLAUDE.md
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
   1 # CLAUDE.md
   2
   3 This file provides guidance to Claude Code (claude.ai/code) when working with code in this reposito
     ry.
   4
   5 ## What this is
   6
   7 A minimal change-data-capture (CDC) demo: replicate an `orders` table between two
   8 separate PostgreSQL instances over **logical WAL decoding**. A producer writes to
   9 the **source** db; a consumer streams the source WAL off a logical replication slot,
  10 decodes the `pgoutput` INSERT/UPDATE/DELETE messages, and replays them onto a
  11 duplicate table in a **target** db. The target is built entirely from the log — no
  12 app writes to it directly. The apply side is hand-rolled in Go (no Debezium).
  13
  14 Module: `github.com/aktis/postgres-wal-demo`, Go 1.25. Deps: `jackc/pglogrepl`
  15 (replication protocol + pgoutput parsing) and `jackc/pgx/v5` (SQL + raw `pgconn`).
  16
  17 `docs/NARRATIVE.md` is the authoritative deep-dive — read it for the full mental
  18 model, the §7 gotchas list, and the end-to-end flow.
  19
  20 ## Commands
  21
  22 Everything goes through the Makefile (`make help` lists targets). Demo run order
  23 matters — **consumer before producer** (a slot does not back-fill; it only streams
  24 WAL written after it was created):
  25
  26 ```
  27 make up          # start source(5433)+target(5434) postgres, wait until healthy
  28 make consumer    # terminal 1 — ensures pub+slot on source, streams (empty so far)
  29 make producer    # terminal 2 — random INSERT/UPDATE/DELETE on source every ~2s
  30 make show        # both orders tables side by side
  31 make diff        # IN SYNC ✓ / OUT OF SYNC ✗
  32 ```
  33
  34 Build / inspect / teardown:
  35
  36 ```
  37 make build       # go build ./...        (no test suite exists)
  38 make vet         # go vet ./...
  39 make slots       # list replication slots on source
  40 make drop-slot   # force-drop slot if a consumer died uncleanly (orphan slot pins WAL)
  41 make psql-src / psql-dst
  42 make down        # stop, keep volumes;  make clean  also wipes data volumes
  43 ```
  44
  45 Config is env-driven (`make env` copies `.env.example` → `.env`; Makefile auto-loads
  46 `.env`). To run a binary directly, env must be exported: `go run ./cmd/consumer`.
  47                                                                                                         48 ## Architecture
  49                                                                                                         50 Three components, three DSNs — keep them straight (a common stumble):
  51                                                                                                         52 - `cmd/producer/main.go` — connects to source only (`PG_SOURCE_DSN`, a `pgxpool`).
  53   Creates `orders` (`id BIGSERIAL PRIMARY KEY`, `REPLICA IDENTITY DEFAULT`), then
  54   loops random 50% INSERT / 30% UPDATE / 20% DELETE; UPDATE/DELETE fall back to
  55   INSERT when empty. ctrl-c cancels the context and exits clean.
  56 - `cmd/consumer/main.go` — the orchestration. Setup: ensure target `orders`
  57   (`id BIGINT PRIMARY KEY` — value arrives from replication, not generated), ensure
  58   `CREATE PUBLICATION … FOR ALL TABLES` (swallows SQLSTATE `42710` duplicate), ensure
  59   logical slot via `pg_create_logical_replication_slot(…, 'pgoutput')`. Then opens a
  60   **raw `pgconn`** over `PG_SOURCE_REPL_DSN` (must carry `replication=database`),
  61   `IdentifySystem` → `StartReplication`, and runs the receive loop: sends a
  62   `StandbyStatusUpdate` every ~10s (keepalive + confirmed LSN), dispatches each
  63   `CopyData` frame by first byte (PrimaryKeepalive vs XLogData).
  64 - `cmd/consumer/apply.go` — the decoder. Turns `pgoutput` binary messages into target
  65   SQL: caches `RelationMessage` by relation ID (column layout + key flags); INSERT →
  66   `INSERT … ON CONFLICT (id) DO UPDATE` (idempotent upsert); UPDATE →
  67   `UPDATE … WHERE <key>` skipping unchanged-TOAST (`'u'`) columns; DELETE →
  68   `DELETE … WHERE <key>`. Begin/Commit/Type/Origin/Truncate ignored. Values arrive as
│                                                    │ ────────────────────────────────────────────────── │
│                       ▐▛███▜▌                      │ What's new                                         │
│                      ▝▜█████▛▘                     │ `OTEL_RESOURCE_ATTRIBUTES` values are now include… │
│                        ▘▘ ▝▝                       │ `claude agents` rows now show `done/total` before… │
│   Opus 4.8 (1M context) with hi… · Claude Max ·    │ `/mcp` now collapses claude.ai connectors you've … │
│   kh@aktis.org's Organization                      │ /release-notes for more                            │
│                  ~/devspace/fab1                   │                                                    │
╰─────────────────────────────────────────────────────────────────────────────────────────────────────────╯

   Fable 5 is now available with the latest version of Claude Code! Run "claude update" to update to
   v2.1.170+
   Opus 4.8 is here! Now defaults to high effort · /effort xhigh for your hardest tasks

❯ /init

⏺ Bash(ls -la && echo "---FILES---" && git ls-files | head -100)
  ⎿  total 112
     drwxr-xr-x@  16 kh  staff    512 Jun  9 19:50 .
     drwxr-xr-x@ 126 kh  staff   4032 Jun  9 16:58 ..
     … +28 lines (ctrl+o to expand)

  Read 3 files (ctrl+o to expand)

⏺ No existing CLAUDE.md. Have enough. Writing it.

⏺ Write(CLAUDE.md)
  ⎿  Wrote 94 lines to CLAUDE.md
       2 # CLAUDE.md
       3 This file provides guidance to Claude Code (claude.ai/code) when working with code in this
         repository.
       4
       5 ## What this is
       6
       7 A minimal change-data-capture (CDC) demo: replicate an `orders` table between two
       8 separate PostgreSQL instances over **logical WAL decoding**. A producer writes to
       9 the **source** db; a consumer streams the source WAL off a logical replication slot,
      10 decodes the `pgoutput` INSERT/UPDATE/DELETE messages, and replays them onto a
     … +85 lines (ctrl+o to expand)

⏺ CLAUDE.md written. No prior one existed.

  Captured what's not obvious from a glance:
  - Commands — Makefile-driven, consumer-before-producer run order, no test suite (make build/vet only),
  env must be loaded.
  - Architecture — three components, three DSNs (source SQL / source replication=database / target SQL),
  the apply.go pgoutput→SQL decode path, compose's wal_level=logical flag.
  - Gotchas — orphan slots pin WAL, active-slot drop fails with 55006, go run & kill footgun, replica
  identity, PG_DROP_SLOT_ON_EXIT.

  Pointed at docs/NARRATIVE.md as the deep-dive rather than duplicating it.

✻ Crunched for 1m 4s · 1 shell still running

! make up
  ⎿  docker compose up -d
      Network fab1_default Creating
      Network fab1_default Created
     … +14 lines (ctrl+o to expand)

! make consumer
  ⎿  Command was manually backgrounded by user with ID: bgd611he8. Output is being written to: /privat
     e/tmp/claude-501/-Users-kh-devspace-fab1/c02a65e1-92bc-4947-9d4e-43cbffbd005e/tasks/bgd611he8.out
     put

! make diffr
  ⎿  make: *** No rule to make target `diffr'.  Stop.

! make producer
  ⎿  Command was manually backgrounded by user with ID: bmvi76tpt. Output is being written to: /privat
     e/tmp/claude-501/-Users-kh-devspace-fab1/c02a65e1-92bc-4947-9d4e-43cbffbd005e/tasks/bmvi76tpt.out
     put

! make diff
  ⎿  IN SYNC ✓

! make show
  ⎿  === SOURCE (5433) ===
      id | total_cents |  status   |          created_at
     ----+-------------+-----------+-------------------------------
     … +14 lines (ctrl+o to expand)

❯ make show

⏺ Demo working. Source and target in sync ✓ — 4 rows matched, CDC pipeline replicating correctly.

✻ Sautéed for 8s · 2 shells still running

! make diff
  ⎿  IN SYNC ✓

! make slots
  ⎿  docker exec -i wal_demo_src psql -U postgres -d waldemo -c "SELECT slot_name, plugin, active, res
     tart_lsn, confirmed_flush_lsn FROM pg_replication_slots;"
        slot_name   |  plugin  | active | restart_lsn | confirmed_flush_lsn
     … +3 lines (ctrl+o to expand)

! make vet
  ⎿  go vet ./...

! make down
  ⎿  docker compose down
      Container wal_demo_dst Stopping
      Container wal_demo_src Stopping
      Container wal_demo_dst Stopped
      Container wal_demo_dst Removing
      Container wal_demo_dst Removed
      Container wal_demo_src Stopped
      Container wal_demo_src Removing
      Container wal_demo_src Removed
      Network fab1_default Removing
      Network fab1_default Removed

⏺ Background command "make consumer" failed with exit code 2

⏺ Consumer exit 2 expected — make down removed the source container while it was streaming, so the
  replication conn dropped. Not a real failure. Slot was active and in sync throughout; vet clean.

✻ Sautéed for 7s · 1 shell still running

❯ make down

⏺ Bash(make down)
  ⎿  docker compose down

⏺ Done. Already torn down from before — no-op. Stack stopped, volumes kept (make clean to wipe).

✻ Sautéed for 15s · 1 shell still running

❯ what shell is still running

⏺ Bash(docker ps -a --filter "name=wal_demo" --format '{{.Names}}: {{.Status}}'; echo "---go---"; pgrep -fl
      'cmd/consumer|cmd/producer|go run' || echo "no go procs")
  ⎿  ---go---
     54371 go run ./cmd/producer

⏺ Producer still alive — background task bmvi76tpt (go run ./cmd/producer, PID 54371). Containers are gone,
  so it's just erroring against a dead source. Classic go run wrapper situation — the compiled child is
  separate too.

⏺ Bash(pgrep -fl 'exe/producer|cmd/producer|go run' ; echo "---"; ps -o pid,ppid,command -p 54371
      2>/dev/null; pgrep -fl producer)
  ⎿  54371 go run ./cmd/producer
     ---
       PID  PPID COMMAND
     … +8 lines (ctrl+o to expand)

⏺ Full tree for make producer (background task bmvi76tpt):

  54356  zsh -c ... make producer      ← the shell still running
  54358   └─ make producer
  54371      └─ go run ./cmd/producer
  54375         └─ producer (compiled binary)   ← actual walsender client

  The shell is PID 54356 (zsh running make producer). It's the live one. Note the binary (54375) is a
  separate child of go run — the README gotcha: killing go run alone leaves it orphaned. Want me to kill
  the tree?

✻ Cooked for 28s · 1 shell still running

❯ kill the tree

⏺ Bash(kill 54375 54371 54358 54356 2>/dev/null; sleep 1; pgrep -fl 'producer|go run' || echo "all dead")
  ⎿  all dead

⏺ Background command "make producer" failed with exit code 144

⏺ Tree dead. All 4 PIDs gone, background task bmvi76tpt exited (144 = SIGTERM). Nothing left running —
  containers down, no go procs.

✻ Baked for 11s

❯   produce a specification for a python web app with a 'stert demo' that runs 'make up', then 'make
  consumer', then 'make producer'. include a 'stop demo' button that cleanly stops all the demo services
  and confirms that there are no running processes from the demo.  After all services are up and running,
  display a dynamic side-by-side display of the producer db table on the left and the consumer db table on
  the right.

⏺ Spec for demo control web app. Write to docs/.

⏺ Write(docs/DEMO_WEBAPP_SPEC.md)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 docs/DEMO_WEBAPP_SPEC.md
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
    1 # Specification — WAL Demo Control Web App
    2
    3 A small Python web app that drives the PostgreSQL logical-WAL CDC demo from a
    4 browser: one button starts the whole pipeline, one button stops it cleanly, and
    5 while it runs the page shows the **source** `orders` table (left) and the
    6 **target** `orders` table (right) updating live, side by side.
    7
    8 This document is the build spec. It does not change the Go demo or the Makefile;
    9 the web app shells out to the existing `make` targets and reads the two databases
   10 directly.
   11
   12 ---
   13
   14 ## 1. Goals
   15
   16 1. **Start demo** — one click brings the pipeline up in the correct order:
   17    `make up` → `make consumer` → `make producer`.
   18 2. **Stop demo** — one click stops every demo service *cleanly* (consumer drops
   19    its replication slot), tears down the containers, and **proves** nothing demo
   20    related is still running.
   21 3. **Live side-by-side view** — once the pipeline is up, the page polls both
   22    databases and renders source `orders` (left) and target `orders` (right),
   23    refreshing without a manual reload, with an IN SYNC / OUT OF SYNC indicator.
   24
   25 Non-goals: editing rows from the UI, auth, multi-user, persistence of demo
   26 history, production hardening. This is a local operator console for one demo on
   27 one machine.
   28
   29 ---
   30
   31 ## 2. Why the ordering and shutdown rules matter
   32
   33 The web app must respect the demo's known footguns (see `docs/NARRATIVE.md` §7).
   34 These drive the spec, so they are stated up front:
   35
   36 - **Consumer before producer.** A replication slot does not back-fill; it only
   37   streams WAL written after it exists. The consumer creates the slot, so it must
   38   be fully streaming before the producer makes its first change — otherwise early
   39   rows are missed and the tables never converge.
   40 - **`go run` is a wrapper.** `make consumer` → `make` → `go run` → a *separately
   41   compiled* child binary. Killing the wrapper leaves the real process (holding the
   42   walsender + slot) alive. The app MUST start each long-running service in its own
   43   **process group / session** and signal the whole group, never a single PID.
   44 - **The consumer must shut down gracefully**, not be hard-killed, so it closes the
   45   replication stream and drops the slot. An orphaned slot pins WAL on the source
   46   forever. Send **SIGINT** (equivalent to ctrl-c) and wait for clean exit; only
   47   escalate to SIGKILL on timeout.
   48 - **Stop is not done until verified.** After stopping, confirm: no `wal_demo_*`
   49   containers, no demo Go processes, and (best effort) no leftover replication slot.
   50
   51 ---
   52
   53 ## 3. Tech stack
   54
   55 | Concern | Choice | Notes |
   56 |--------|--------|-------|
   57 | Language | Python 3.11+ | |
   58 | Web framework | **FastAPI** + Uvicorn | async; clean SSE/WebSocket support |
   59 | Live updates | **Server-Sent Events (SSE)** | one-way server→browser stream fits a read-only liv
      e view; simpler than WebSocket |
   60 | DB driver | **psycopg 3** (`psycopg[binary]`) | direct reads of source (5433) + target (5434) |
   61 | Process control | stdlib `subprocess` + `os` (`setsid`/`killpg`) | process-group lifecycle |
   62 | Frontend | server-rendered HTML + vanilla JS | no build step; one `index.html`, a little JS for
      the SSE subscription |
   63 | Templating | Jinja2 (shipped with FastAPI optional extras) | initial page only |
   64
   65 Rationale: zero front-end toolchain, single `uvicorn` process, everything in the
   66 standard library except FastAPI/psycopg. SSE chosen over WebSocket because data
   67 flow is server→client only.
   68
   69 ---
   70
   71 ## 4. Architecture
   72
   73 ```
   74  browser ──HTTP──▶ FastAPI app ──subprocess(setsid)──▶ make up / consumer / producer
   75     ▲   │                  │
   76     │   └──SSE /events──────┤ polls both DBs every ~1s
   77     │                       └──psycopg──▶ source:5433  target:5434
   78     └─── live tables + status badge
   79 ```
   80
   81 Single FastAPI process. A **DemoManager** singleton owns all mutable state:
   82 the child process handles, the current lifecycle phase, and the last error. The
   83 SSE endpoint and the control endpoints all read/write that one object under an
   84 `asyncio.Lock` so Start/Stop can't interleave.
   85
   86 ### 4.1 Demo lifecycle state machine
   87
   88 ```
   89 IDLE ──start──▶ STARTING_DB ──▶ STARTING_CONSUMER ──▶ STARTING_PRODUCER ──▶ RUNNING
   90   ▲                                                                            │
   91   │                                                                          stop
   92   └────────────── STOPPED ◀── VERIFYING ◀── STOPPING ◀───────────────────────┘
   93                      │
   94                   (on any failure) ──▶ ERROR  (message surfaced to UI)
   95 ```
   96
   97 - `start` is rejected unless state is `IDLE`, `STOPPED`, or `ERROR`.
   98 - `stop` is accepted from any state and is **idempotent** — safe to call when
   99   already stopped (it just re-runs verification).
  100 - Each transition streams a status event to the browser so the Start button can
  101   show progress (“starting databases…”, “waiting for slot…”, “streaming”).
  102
  103 ### 4.2 Process ownership
  104
  105 - `make up` is run **synchronously and waited on** (it blocks on the healthchecks
  106   itself via `make wait`). Capture exit code; non-zero → `ERROR`.
  107 - `make consumer` and `make producer` are **long-running**. Each is launched with
  108   `subprocess.Popen([...], start_new_session=True)` so it becomes a process-group
  109   leader. Store the `Popen` handle and its `pgid` (`os.getpgid(p.pid)`).
  110 - Stdout/stderr of each is redirected to a per-service log file under a run dir
  111   (e.g. `./.demo-run/consumer.log`) and also tailed into the status stream for
  112   display/debugging.
  113
  114 ### 4.3 "Consumer is ready" gate
  115
  116 Do not start the producer on a fixed sleep. Gate on the slot actually being
  117 **active**. After launching the consumer, poll the source:
  118
  119 ```sql
  120 SELECT active FROM pg_replication_slots WHERE slot_name = 'wal_demo_slot';
  121 ```
  122
  123 Proceed to the producer once this returns `active = true` (slot exists and a
  124 walsender holds it). Time out after ~30s → `ERROR` with the consumer log tail.
  125 This is the programmatic equivalent of "watch the consumer say `streaming …`".
  126
  127 ---
  128
  129 ## 5. HTTP API
  130
  131 | Method | Path | Purpose | Response |
  132 |-------|------|---------|----------|
  133 | `GET` | `/` | Serve the console page | HTML |
  134 | `POST` | `/api/start` | Begin the start sequence (returns immediately; progress via SSE) | `{sta
      te, message}` |
  135 | `POST` | `/api/stop` | Stop everything, tear down, verify | `{state, verification}` (see §7) |
  136 | `GET` | `/api/status` | Current state snapshot (for initial load / reconnically) | `{state, mess
      age, since}` |
  137 | `GET` | `/api/tables` | One-shot fetch of both tables | `{source: [...], target: [...], in_sync,
       counts}` |
  138 | `GET` | `/events` | **SSE** stream of `status` and `tables` events | `text/event-stream` |
  139
  140 `POST /api/start` kicks off the sequence as an `asyncio` background task and
  141 returns `202`-style immediately with the initial `STARTING_DB` state; the client
  142 follows progress on `/events`. Concurrent `start` while not idle → `409`.
  143
  144 ### 5.1 SSE event types on `/events`
  145
  146 - `event: status` — `{state, message, logs?: [...]}` whenever the phase changes
  147   or a notable log line appears.
  148 - `event: tables` — `{source, target, in_sync, source_count, target_count, ts}`
  149   emitted every poll interval **while `RUNNING`** (and once on entering it).
  150
  151 The server runs a single background poll loop (interval configurable, default
  152 1000 ms) that queries both DBs and fans the result out to all connected SSE
  153 clients. When not `RUNNING`, the loop idles (no DB hits) and emits only status.
  154
  155 ---
  156
  157 ## 6. Reading the two tables
  158
  159 For each tick the poll loop runs, against source (5433) and target (5434):
  160
  161 ```sql
  162 SELECT id, total_cents, status, created_at
  163 FROM orders
  164 ORDER BY id;
  165 ```
  166
  167 If the `orders` table does not exist yet (producer hasn't created it on the
  168 source, or consumer hasn't created it on the target), treat as an **empty result**
  169 rather than an error and show "no rows yet". Connections are short-lived per tick
  170 or pooled; either is fine at 1 Hz.
  171
  172 **In-sync check** mirrors `make diff`: compare the `(id, total_cents, status)`
  173 projection of both ordered result sets (ignore `created_at` formatting). Equal →
  174 `in_sync = true`. The badge reads **IN SYNC ✓** / **OUT OF SYNC ✗**; transient
  175 out-of-sync during heavy producer activity is normal and expected.
  176
  177 DSNs/ports come from the same `.env` the Makefile uses (default source
  178 `localhost:5433`, target `localhost:5434`, db `waldemo`, user/pass `postgres`).
  179 The app loads `.env` so it stays consistent with the demo.
  180
  181 ---
  182
  183 ## 7. Stop & verification (the important part)
  184
  185 `POST /api/stop` performs, in order:
  186
  187 1. **Stop the producer** — send `SIGINT` to its process group
  188    (`os.killpg(pgid, signal.SIGINT)`); wait up to ~5s; escalate to `SIGKILL` on
  189    timeout. (Producer holds no slot, so order vs consumer is not critical, but
  190    stopping writes first makes the final state quiescent.)
  191 2. **Stop the consumer gracefully** — send `SIGINT` to its process group; wait up
  192    to ~15s for clean exit. The consumer's own shutdown path closes the replication
  193    stream and (default `PG_DROP_SLOT_ON_EXIT=true`) drops the slot. Only on
  194    timeout escalate to `SIGKILL` — and flag in the response that the slot may be
  195    orphaned.
  196 3. **Tear down containers** — run `make down` synchronously (keeps volumes;
  197    `make clean` is offered separately, see §9).
  198 4. **Verify** and return a structured report. The demo is considered stopped only
  199    if all checks pass:
  200
  201 | Check | How | Pass condition |
  202 |-------|-----|----------------|
  203 | No demo containers | `docker ps -a --filter name=wal_demo --format '{{.Names}}'` | empty |
  204 | No consumer/producer processes | scan for the launched pgids **and** a fallback `pgrep -f 'cmd/(
      consumer|producer)\|exe/(consumer\|producer)'` | none found |
  205 | Process handles reaped | `Popen.poll()` is not None for both | both exited |
  206 | No leftover slot (best effort) | if source still reachable: `SELECT count(*) FROM pg_replication
      _slots WHERE slot_name='wal_demo_slot'` | `0` (or "n/a — source down", which is also fine since th
      e slot dies with the container) |
  207
  208 The fallback process scan exists precisely because of the `go run` wrapper
  209 gotcha: even though the app tracks pgids, it double-checks by pattern so a stray
  210 orphaned child binary cannot hide. Response shape:
  211
  212 ```json
  213 {
  214   "state": "STOPPED",
  215   "verification": {
  216     "ok": true,
  217     "containers": [],
  218     "processes": [],
  219     "slot_present": false,
  220     "warnings": []
  221   }
  222 }
  223 ```
  224
  225 `ok: false` with populated `processes`/`containers` and a `warnings` list (e.g.
  226 "consumer required SIGKILL; slot may be orphaned, run `make drop-slot`") when any
  227 check fails. The UI surfaces this verbatim — the Stop button is not "done" until
  228 `ok: true`.
  229
  230 On app shutdown (SIGINT to uvicorn) the same stop routine runs so quitting the
  231 server never leaves the demo running.
  232
  233 ---
  234
  235 ## 8. Frontend
  236
  237 Single page, server-rendered shell + vanilla JS:
  238
  239 - **Header**: title, a state badge (color-coded: grey IDLE, amber STARTING/STOPPING,
  240   green RUNNING, red ERROR), and the IN SYNC / OUT OF SYNC indicator when running.
  241 - **Controls**: **Start demo** and **Stop demo** buttons. Start is disabled unless
  242   state ∈ {IDLE, STOPPED, ERROR}; Stop is disabled only in {IDLE}. During
  243   transitions both show a spinner and the current phase message.
  244 - **Side-by-side tables**: two columns — left **SOURCE (5433)**, right
  245   **TARGET (5434)** — each an HTML table of `id | total_cents | status | created_at`,
  246   re-rendered on every `tables` SSE event. Show row counts per side. Optionally
  247   highlight rows present on one side but not the other (visualizes replication lag).
  248 - **Log/status strip**: a small scrolling area showing the latest status messages
  249   and tailed consumer/producer log lines, useful when something errors.
  250
  251 JS responsibilities: open `EventSource('/events')`; on `status` update the badge +
  252 buttons; on `tables` re-render both tables and the sync badge; POST to
  253 `/api/start` and `/api/stop` on button clicks; reflect returned verification on
  254 stop. Reconnect the EventSource automatically on drop and re-sync via
  255 `/api/status`.
  256
  257 ---
  258
  259 ## 9. Configuration
  260
  261 Read from `.env` (same file the Makefile loads) plus a few app-only settings:
  262
  263 | Var | Default | Meaning |
  264 |-----|---------|---------|
  265 | `PG_SOURCE_DSN` / host+port | `localhost:5433/waldemo` | source reads |
  266 | `PG_TARGET_DSN` / host+port | `localhost:5434/waldemo` | target reads |
  267 | `PG_SLOT` | `wal_demo_slot` | slot name for the readiness gate + verify |
  268 | `DEMO_POLL_INTERVAL_MS` | `1000` | table refresh cadence |
  269 | `DEMO_CONSUMER_READY_TIMEOUT_S` | `30` | slot-active gate timeout |
  270 | `DEMO_GRACEFUL_STOP_TIMEOUT_S` | `15` | consumer SIGINT wait before SIGKILL |
  271 | `DEMO_MAKE_DIR` | repo root | cwd for `make` invocations |
  272 | `DEMO_INCLUDE_CLEAN` | `false` | if true, Stop offers `make clean` (wipe volumes) |
  273
  274 The app must run with its working directory at (or pointed via `DEMO_MAKE_DIR` to)
  275 the repo root so `make` and `docker compose` resolve correctly, and it requires
  276 `docker`, `docker compose`, `make`, and `go` on `PATH` — surface a clear error on
  277 startup if any are missing.
  278
  279 ---
  280
  281 ## 10. Suggested project layout
  282
  283 ```
  284 webapp/
  285   app/
  286     main.py            # FastAPI app, routes, SSE
  287     manager.py         # DemoManager: state machine, process lifecycle, verify
  288     db.py              # psycopg reads of source + target, in_sync compare
  289     config.py          # env loading (reuses .env)
  290     templates/index.html
  291     static/app.js
  292   pyproject.toml       # fastapi, uvicorn, psycopg[binary], jinja2
  293   README.md            # "uvicorn app.main:app" + open localhost:8000
  294 ```
  295
  296 A `make webapp` target (added to the existing Makefile) that runs
  297 `uvicorn app.main:app --reload --port 8000` would keep entry consistent with the
  298 rest of the demo, but is optional.
  299
  300 ---
  301
  302 ## 11. Edge cases & error handling
  303
  304 - **Start while containers already up** (left over from a CLI run): `make up` is
  305   idempotent; the readiness gate still applies. If a stale slot exists, the
  306   consumer reuses it — acceptable.
  307 - **Slot never goes active within timeout** → `ERROR`, show consumer log tail
  308   (common cause: `wal_level` not logical, or repl DSN missing `replication=database`).
  309 - **Producer dies but consumer lives** (or vice versa): the poll loop keeps
  separate child of go run — the README gotcha: killing go run alone leaves it orphaned. Want me to kill
  the tree?

✻ Cooked for 28s · 1 shell still running

❯ kill the tree

⏺ Bash(kill 54375 54371 54358 54356 2>/dev/null; sleep 1; pgrep -fl 'producer|go run' || echo "all dead")
  ⎿  all dead

⏺ Background command "make producer" failed with exit code 144

⏺ Tree dead. All 4 PIDs gone, background task bmvi76tpt exited (144 = SIGTERM). Nothing left running —
  containers down, no go procs.

✻ Baked for 11s

❯   produce a specification for a python web app with a 'stert demo' that runs 'make up', then 'make
  consumer', then 'make producer'. include a 'stop demo' button that cleanly stops all the demo services
  and confirms that there are no running processes from the demo.  After all services are up and running,
  display a dynamic side-by-side display of the producer db table on the left and the consumer db table on
  the right.

⏺ Spec for demo control web app. Write to docs/.

⏺ Write(docs/DEMO_WEBAPP_SPEC.md)
  ⎿  Wrote 335 lines to docs/DEMO_WEBAPP_SPEC.md
       1 # Specification — WAL Demo Control Web App
       2
       3 A small Python web app that drives the PostgreSQL logical-WAL CDC demo from a
       4 browser: one button starts the whole pipeline, one button stops it cleanly, and
       5 while it runs the page shows the **source** `orders` table (left) and the
       6 **target** `orders` table (right) updating live, side by side.
       7
       8 This document is the build spec. It does not change the Go demo or the Makefile;
       9 the web app shells out to the existing `make` targets and reads the two databases
      10 directly.
     … +335 lines (ctrl+o to expand)

⏺ Spec written → docs/DEMO_WEBAPP_SPEC.md.

  Key decisions, why:

  - FastAPI + SSE + psycopg3. One uvicorn process, no JS build step. Data flows server→browser only, so SSE
  beats WebSocket.
  - Process groups, not PIDs. Each make consumer/make producer launched start_new_session=True → signal
  whole group with killpg. Directly solves the go run wrapper gotcha you hit — killing the wrapper alone
  orphans the binary.
  - Producer gated on slot active, not a sleep. Poll pg_replication_slots.active = true before starting
  producer → no missed early rows (slot doesn't back-fill).
  - Stop = graceful SIGINT to consumer, wait, only then SIGKILL. Lets consumer drop its slot so no WAL
  pinned. SIGKILL fallback flags "run make drop-slot".
  - Stop not "done" until verified. Checks: no wal_demo_* containers, no demo procs (tracked pgids +
  fallback pgrep pattern), handles reaped, slot gone. Returns ok:true/false with the exact stragglers
  named.

  Side-by-side: single poll loop reads both DBs at 1 Hz, fans tables events to all SSE clients, IN SYNC
  badge mirrors make diff.

  Spec only — no Go/Makefile changes. Want me to scaffold the webapp/ implementation next?

✻ Sautéed for 1m 49s

❯ scaffold the webapp/ implementation

⏺ Building full scaffold per spec. Check .env format first, then write all files.

⏺ Bash(cat .env.example; echo "---PYTHON---"; which python3 uvicorn 2>/dev/null; python3 --version)
  ⎿  # --- Source (port 5433, wal_level=logical) ---

     # Normal SQL on the source: producer writes here; consumer creates the
     … +29 lines (ctrl+o to expand)

⏺ Write(webapp/pyproject.toml)
  ⎿  Wrote 15 lines to webapp/pyproject.toml
       1 [project]
       2 name = "wal-demo-webapp"
       3 version = "0.1.0"
       4 description = "Browser console for the PostgreSQL logical-WAL CDC demo"
       5 requires-python = ">=3.11"
       6 dependencies = [
       7     "fastapi>=0.110",
       8     "uvicorn[standard]>=0.29",
       9     "psycopg[binary]>=3.1",
      10     "jinja2>=3.1",
     … +5 lines (ctrl+o to expand)

⏺ Write(webapp/app/__init__.py)
  ⎿  Wrote 1 lines to webapp/app/__init__.py
      1 """WAL demo control web app."""

⏺ Write(webapp/app/config.py)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 webapp/app/config.py
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
   1 """Configuration for the WAL demo web app.
   2
   3 Loads the same ``.env`` the Makefile uses (so DSNs stay consistent with the demo)
   4 plus a few app-only settings. The repo root is located by walking up from this
   5 file until a ``Makefile`` is found, so ``make``/``docker compose`` run in the
   6 right directory regardless of where uvicorn was started.
   7 """
   8
   9 from __future__ import annotations
  10
  11 import os
  12 from dataclasses import dataclass
  13 from pathlib import Path
  14
  15 from dotenv import load_dotenv
  16
  17
  18 def _find_repo_root(start: Path) -> Path:
  19     for parent in [start, *start.parents]:
  20         if (parent / "Makefile").is_file():
  21             return parent
  22     # Fallback: parent of the webapp/ dir.
  23     return start.parents[1]
  24
  25
  26 # webapp/app/config.py -> repo root is two levels up from app/.
  27 _THIS = Path(__file__).resolve()
  28 REPO_ROOT = Path(os.environ.get("DEMO_MAKE_DIR", _find_repo_root(_THIS.parent)))
  29
  30 # Load .env from the repo root if present (does not override real env vars).
  31 load_dotenv(REPO_ROOT / ".env")
  32
  33
  34 def _int(name: str, default: int) -> int:
  35     try:
  36         return int(os.environ.get(name, default))
  37     except ValueError:
  38         return default
  39
  40
  41 def _bool(name: str, default: bool) -> bool:
  42     v = os.environ.get(name)
  43     if v is None:
  44         return default
  45     return v.strip().lower() in {"1", "true", "yes", "on"}
  46
  47
  48 @dataclass(frozen=True)
  49 class Config:
  50     repo_root: Path = REPO_ROOT

⏺ Bash(cat .env.example; echo "---PYTHON---"; which python3 uvicorn 2>/dev/null; python3 --version)
  ⎿  # --- Source (port 5433, wal_level=logical) ---

     # Normal SQL on the source: producer writes here; consumer creates the
     … +29 lines (ctrl+o to expand)

⏺ Write(webapp/pyproject.toml)
  ⎿  Wrote 15 lines to webapp/pyproject.toml
       1 [project]
       2 name = "wal-demo-webapp"
       3 version = "0.1.0"
       4 description = "Browser console for the PostgreSQL logical-WAL CDC demo"
       5 requires-python = ">=3.11"
       6 dependencies = [
       7     "fastapi>=0.110",
       8     "uvicorn[standard]>=0.29",
       9     "psycopg[binary]>=3.1",
      10     "jinja2>=3.1",
     … +5 lines (ctrl+o to expand)

⏺ Write(webapp/app/__init__.py)
  ⎿  Wrote 1 lines to webapp/app/__init__.py
      1 """WAL demo control web app."""

⏺ Write(webapp/app/config.py)
  ⎿  Wrote 76 lines to webapp/app/config.py
      1 """Configuration for the WAL demo web app.
      2
      3 Loads the same ``.env`` the Makefile uses (so DSNs stay consistent with the demo)
      4 plus a few app-only settings. The repo root is located by walking up from this
      5 file until a ``Makefile`` is found, so ``make``/``docker compose`` run in the
      6 right directory regardless of where uvicorn was started.
      7 """
      8
      9 from __future__ import annotations
     … +66 lines (ctrl+o to expand)

⏺ Write(webapp/app/db.py)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 webapp/app/db.py
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
    1 """Read-only access to the source and target ``orders`` tables.
    2
    3 Everything here is best-effort: during startup/shutdown a database or table may
    4 not exist yet, which is reported as an empty result rather than an error so the
    5 poll loop never crashes.
    6 """
    7
    8 from __future__ import annotations
    9
   10 import asyncio
   11 from dataclasses import dataclass, field
   12 from typing import Any
   13
   14 import psycopg
   15
   16 from .config import config
   17
   18 ORDERS_QUERY = (
   19     "SELECT id, total_cents, status, created_at FROM orders ORDER BY id"
   20 )
   21
   22 SLOT_ACTIVE_QUERY = (
   23     "SELECT active FROM pg_replication_slots WHERE slot_name = %s"
   24 )
   25
   26 SLOT_COUNT_QUERY = (
   27     "SELECT count(*) FROM pg_replication_slots WHERE slot_name = %s"
   28 )
   29
   30
   31 @dataclass
   32 class TableSnapshot:
   33     rows: list[dict[str, Any]] = field(default_factory=list)
   34     available: bool = True  # False when the DB/table could not be read
   35     error: str | None = None
   36
   37     @property
   38     def count(self) -> int:
   39         return len(self.rows)
   40
   41
   42 def _read_orders(dsn: str) -> TableSnapshot:
   43     try:
   44         with psycopg.connect(dsn, connect_timeout=2) as conn:
   45             with conn.cursor() as cur:
   46                 try:
   47                     cur.execute(ORDERS_QUERY)
   48                 except psycopg.errors.UndefinedTable:
   49                     # Table not created yet — treat as empty, not an error.
   50                     return TableSnapshot(rows=[], available=True)
   51                 cols = [d.name for d in cur.description]
   52                 rows = [dict(zip(cols, r)) for r in cur.fetchall()]
   53                 # created_at -> ISO string for JSON.
   54                 for row in rows:
   55                     ca = row.get("created_at")
   56                     if ca is not None:
   57                         row["created_at"] = ca.isoformat(sep=" ", timespec="seconds")
   58                 return TableSnapshot(rows=rows, available=True)
   59     except Exception as exc:  # noqa: BLE001 - surfaced to UI, never fatal
   60         return TableSnapshot(rows=[], available=False, error=str(exc))
   61
   62
   63 def _sync_key(rows: list[dict[str, Any]]) -> list[tuple]:
   64     # Mirror `make diff`: compare (id, total_cents, status), ignore created_at.
   65     return [(r.get("id"), r.get("total_cents"), r.get("status")) for r in rows]
   66
   67
   68 def read_both_sync() -> dict[str, Any]:
   69     src = _read_orders(config.source_dsn)
   70     tgt = _read_orders(config.target_dsn)
   71     in_sync = (
   72         src.available
   73         and tgt.available
   74         and _sync_key(src.rows) == _sync_key(tgt.rows)
   75     )
   76     return {
   77         "source": src.rows,
   78         "target": tgt.rows,
   79         "source_count": src.count,
   80         "target_count": tgt.count,
   81         "source_available": src.available,
   82         "target_available": tgt.available,
   83         "source_error": src.error,
   84         "target_error": tgt.error,
   85         "in_sync": in_sync,
   86     }
   87
   88
   89 async def read_both() -> dict[str, Any]:
   90     """Async wrapper — runs the blocking reads in a thread."""
   91     return await asyncio.to_thread(read_both_sync)
   92
   93
   94 def _scalar(dsn: str, query: str, *params: Any) -> Any:
   95     with psycopg.connect(dsn, connect_timeout=2) as conn:
   96         with conn.cursor() as cur:
   97             cur.execute(query, params)
   98             row = cur.fetchone()
       5 requires-python = ">=3.11"
       6 dependencies = [
       7     "fastapi>=0.110",
       8     "uvicorn[standard]>=0.29",
       9     "psycopg[binary]>=3.1",
      10     "jinja2>=3.1",
     … +5 lines (ctrl+o to expand)

⏺ Write(webapp/app/__init__.py)
  ⎿  Wrote 1 lines to webapp/app/__init__.py
      1 """WAL demo control web app."""

⏺ Write(webapp/app/config.py)
  ⎿  Wrote 76 lines to webapp/app/config.py
      1 """Configuration for the WAL demo web app.
      2
      3 Loads the same ``.env`` the Makefile uses (so DSNs stay consistent with the demo)
      4 plus a few app-only settings. The repo root is located by walking up from this
      5 file until a ``Makefile`` is found, so ``make``/``docker compose`` run in the
      6 right directory regardless of where uvicorn was started.
      7 """
      8
      9 from __future__ import annotations
     … +66 lines (ctrl+o to expand)

⏺ Write(webapp/app/db.py)
  ⎿  Wrote 124 lines to webapp/app/db.py
       1 """Read-only access to the source and target ``orders`` tables.
       2
       3 Everything here is best-effort: during startup/shutdown a database or table may
       4 not exist yet, which is reported as an empty result rather than an error so the
       5 poll loop never crashes.
       6 """
       7
       8 from __future__ import annotations
       9
      10 import asyncio
     … +114 lines (ctrl+o to expand)

⏺ Write(webapp/app/manager.py)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 webapp/app/manager.py
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
    1 """DemoManager — owns the demo lifecycle, child processes, and verification.
    2
    3 Lifecycle:
    4
    5     IDLE -> STARTING_DB -> STARTING_CONSUMER -> STARTING_PRODUCER -> RUNNING
    6                                                                        |
    7     STOPPED <- VERIFYING <- STOPPING <--------------------------------- (stop)
    8
    9 Any failure transitions to ERROR with a message. ``stop`` is idempotent.
   10
   11 Process handling honours the demo's footguns:
   12   * consumer is started and gated on its replication slot going *active* before
   13     the producer launches (a slot does not back-fill);
   14   * each long-running service runs in its own process group (``start_new_session``)
   15     so the whole tree is signalled, never just the ``go run`` wrapper;
   16   * the consumer is stopped with SIGINT (graceful) so it drops its slot, only
   17     escalating to SIGKILL on timeout.
   18 """
   19
   20 from __future__ import annotations
   21
   22 import asyncio
   23 import os
   24 import re
   25 import signal
   26 import subprocess
   27 import time
   28 from dataclasses import dataclass, field
   29 from enum import Enum
   30 from pathlib import Path
   31
   32 from . import db
   33 from .config import config
   34
   35
   36 class State(str, Enum):
   37     IDLE = "IDLE"
   38     STARTING_DB = "STARTING_DB"
   39     STARTING_CONSUMER = "STARTING_CONSUMER"
   40     STARTING_PRODUCER = "STARTING_PRODUCER"
   41     RUNNING = "RUNNING"
   42     STOPPING = "STOPPING"
   43     VERIFYING = "VERIFYING"
   44     STOPPED = "STOPPED"
   45     ERROR = "ERROR"
   46
   47
   48 START_ALLOWED_FROM = {State.IDLE, State.STOPPED, State.ERROR}
   49
   50 # Fallback scan for stray demo processes (catches the go-run orphan binary).
   51 PROC_PATTERN = re.compile(r"(cmd/(consumer|producer)|exe/(consumer|producer)|/(consumer|producer)\
      b)")
   52
   53 RUN_DIR = config.repo_root / ".demo-run"
   54
   55
   56 @dataclass
   57 class Service:
   58     name: str  # "consumer" | "producer"
   59     proc: subprocess.Popen | None = None
   60     pgid: int | None = None
   61     log_path: Path | None = None
   62
   63     @property
   64     def running(self) -> bool:
   65         return self.proc is not None and self.proc.poll() is None
   66
   67
   68 @dataclass
   69 class ManagerState:
   70     state: State = State.IDLE
   71     message: str = "idle"
   72     since: float = field(default_factory=time.time)
   73     last_verification: dict | None = None
   74
   75
   76 class DemoManager:
   77     def __init__(self) -> None:
   78         self._lock = asyncio.Lock()
   79         self._state = ManagerState()
   80         self.consumer = Service("consumer")
   81         self.producer = Service("producer")
   82         # Notified on every state change so the SSE stream can push promptly.
   83         self.changed = asyncio.Event()
   84
   85     # ---- state helpers -------------------------------------------------
   86
   87     @property
   88     def snapshot(self) -> dict:
   89         s = self._state
   90         return {
   91             "state": s.state.value,
   92             "message": s.message,
   93             "since": s.since,
   94             "consumer_running": self.consumer.running,
   95             "producer_running": self.producer.running,
   96             "verification": s.last_verification,
   97         }
   98
   99     def _set(self, state: State, message: str) -> None:
  100         self._state.state = state
  101         self._state.message = message
  102         self._state.since = time.time()
  103         self.changed.set()
  104
  105     # ---- subprocess plumbing ------------------------------------------
  106
  107     def _run_make(self, target: str, timeout: int | None = None) -> subprocess.CompletedProcess:
  108         """Run a blocking make target in the repo root."""
  109         return subprocess.run(
  110             ["make", target],
  111             cwd=config.repo_root,
  112             capture_output=True,
  113             text=True,
  114             timeout=timeout,
  115         )
  116
  117     def _launch_service(self, svc: Service, target: str) -> None:
  118         RUN_DIR.mkdir(exist_ok=True)
  119         svc.log_path = RUN_DIR / f"{svc.name}.log"
  120         logf = open(svc.log_path, "wb")
  121         # start_new_session=True -> child is a process-group leader; we signal
  122         # the whole group, so the go-run wrapper AND its compiled child die.
  123         svc.proc = subprocess.Popen(
  124             ["make", target],
  125             cwd=config.repo_root,
  126             stdout=logf,
  127             stderr=subprocess.STDOUT,
  128             start_new_session=True,
  129         )
  130         svc.pgid = os.getpgid(svc.proc.pid)
  131
  132     def _signal_group(self, svc: Service, sig: int) -> None:
  133         if svc.pgid is None:
  134             return
  135         try:
  136             os.killpg(svc.pgid, sig)
  137         except ProcessLookupError:
  138             pass
  139
  140     async def _stop_service(self, svc: Service, timeout: int) -> bool:
  141         """SIGINT the group, wait, escalate to SIGKILL. Returns True if graceful."""
  142         if not svc.running:
  143             return True
  144         self._signal_group(svc, signal.SIGINT)
  145         deadline = time.time() + timeout
  146         while time.time() < deadline:
  147             if svc.proc.poll() is not None:
  148                 return True
  149             await asyncio.sleep(0.25)
  150         # Timed out — hard kill the whole group.
  151         self._signal_group(svc, signal.SIGKILL)
  152         try:
  153             await asyncio.to_thread(svc.proc.wait, 5)
  154         except Exception:  # noqa: BLE001
  155             pass
  156         return False
  157
  158     # ---- start ---------------------------------------------------------
  159
  160     async def start(self) -> dict:
  161         async with self._lock:
  162             if self._state.state not in START_ALLOWED_FROM:
  163                 return {"ok": False, "state": self._state.state.value,
  164                         "message": f"cannot start from {self._state.state.value}"}
  165             self._set(State.STARTING_DB, "starting databases (make up)…")
  166
  167         # Run the heavy lifting outside the lock so the SSE stream keeps flowing,
  168         # but guard re-entry with a simple state check.
  169         try:
  170             await self._do_start()
  171             return {"ok": True, "state": self._state.state.value, "message": self._state.message}
  172         except Exception as exc:  # noqa: BLE001
  173             self._set(State.ERROR, f"start failed: {exc}")
  174             return {"ok": False, "state": State.ERROR.value, "message": str(exc)}
  175
  176     async def _do_start(self) -> None:
  177         # 1. Databases (blocks on healthchecks via `make up` -> `make wait`).
  178         self._set(State.STARTING_DB, "starting databases (make up)…")
  179         up = await asyncio.to_thread(self._run_make, "up", 180)
  180         if up.returncode != 0:
  181             raise RuntimeError(f"make up failed: {up.stderr.strip() or up.stdout.strip()}")
  182
  183         # 2. Consumer — must be streaming before the producer writes.
  184         self._set(State.STARTING_CONSUMER, "starting consumer (make consumer)…")
  185         self._launch_service(self.consumer, "consumer")
  186
  187         # Gate on the slot going active rather than a fixed sleep.
  188         deadline = time.time() + config.consumer_ready_timeout_s
  189         while True:
  190             if not self.consumer.running:
  191                 tail = self._log_tail(self.consumer)
  192                 raise RuntimeError(f"consumer exited during startup:\n{tail}")
  193             if await db.slot_active():
  194                 break
  195             if time.time() > deadline:
  196                 tail = self._log_tail(self.consumer)
  197                 raise RuntimeError(
  198                     f"consumer slot '{config.slot}' not active after "
  199                     f"{config.consumer_ready_timeout_s}s:\n{tail}"
  200                 )
  201             self._set(State.STARTING_CONSUMER, "waiting for replication slot to go active…")
  202             await asyncio.sleep(0.5)
  203
  204         # 3. Producer.
  205         self._set(State.STARTING_PRODUCER, "starting producer (make producer)…")
  206         self._launch_service(self.producer, "producer")
  207         await asyncio.sleep(0.5)
  208         if not self.producer.running:
  209             tail = self._log_tail(self.producer)
  210             raise RuntimeError(f"producer exited during startup:\n{tail}")
  211
  212         self._set(State.RUNNING, "running — streaming changes")
  213
  214     # ---- stop ----------------------------------------------------------
  215
  216     async def stop(self) -> dict:
  217         async with self._lock:
  218             self._set(State.STOPPING, "stopping demo services…")
  219
  220         # Producer first (stop writes), then consumer gracefully so it drops the slot.
  221         self._set(State.STOPPING, "stopping producer…")
  222         await self._stop_service(self.producer, config.producer_stop_timeout_s)
  223
  224         self._set(State.STOPPING, "stopping consumer (graceful, dropping slot)…")
  225         consumer_graceful = await self._stop_service(self.consumer, config.graceful_stop_timeout_s
      )
  226
  227         self._set(State.STOPPING, "tearing down containers (make down)…")
  228         teardown = "clean" if config.include_clean else "down"
  229         down = await asyncio.to_thread(self._run_make, teardown, 120)
  230
  231         self._set(State.VERIFYING, "verifying no demo processes remain…")
  232         verification = await self._verify(consumer_graceful, down)
  233         self._state.last_verification = verification
  234         self._set(State.STOPPED, "stopped" if verification["ok"] else "stopped with warnings")
  235         return {"state": State.STOPPED.value, "verification": verification}
  236
  237     async def _verify(self, consumer_graceful: bool, down: subprocess.CompletedProcess) -> dict:
  238         warnings: list[str] = []
  239
  240         # 1. No demo containers.
  241         containers = await asyncio.to_thread(self._list_containers)
  242         if containers:
  243             warnings.append(f"containers still present: {', '.join(containers)}")
  244
  245         # 2/3. No demo processes + handles reaped.
  246         for svc in (self.consumer, self.producer):
  247             if svc.running:
  248                 warnings.append(f"{svc.name} process still running (pgid {svc.pgid})")
  249         processes = await asyncio.to_thread(self._scan_processes)
  250         if processes:
  251             warnings.append(f"stray demo processes: {processes}")
  252
  253         # 4. No leftover slot (best effort; None = source down, which is fine).
  254         slot_present = await db.slot_present()
  255         if slot_present is True:
  256             warnings.append(
  257                 f"replication slot '{config.slot}' still present — run `make drop-slot`"
  258             )
  259         if not consumer_graceful:
  260             warnings.append("consumer required SIGKILL; slot may be orphaned")
  261         if down.returncode != 0:
  262             warnings.append(f"teardown make exited {down.returncode}: {down.stderr.strip()}")
  263
  264         ok = not warnings
  265         return {
  266             "ok": ok,
  267             "containers": containers,
  268             "processes": processes,
  269             "slot_present": slot_present,
  270             "warnings": warnings,
  271         }
  272
  273     # ---- introspection helpers ----------------------------------------
  274
  275     def _list_containers(self) -> list[str]:
  276         try:
  277             out = subprocess.run(
  278                 ["docker", "ps", "-a", "--filter", f"name={config.container_filter}",
  279                  "--format", "{{.Names}}"],
  280                 capture_output=True, text=True, timeout=15,
  281             )
  282             return [ln for ln in out.stdout.splitlines() if ln.strip()]
  283         except Exception:  # noqa: BLE001
  284             return []
  285
  286     def _scan_processes(self) -> list[str]:
  287         """Fallback pattern scan for stray consumer/producer procs."""
  288         try:
  289             out = subprocess.run(
  290                 ["pgrep", "-fl", "consumer|producer"],
  291                 capture_output=True, text=True, timeout=10,
  292             )
  293         except Exception:  # noqa: BLE001
  294             return []
      1 """Configuration for the WAL demo web app.
      2
      3 Loads the same ``.env`` the Makefile uses (so DSNs stay consistent with the demo)
      4 plus a few app-only settings. The repo root is located by walking up from this
      5 file until a ``Makefile`` is found, so ``make``/``docker compose`` run in the
      6 right directory regardless of where uvicorn was started.
      7 """
      8
      9 from __future__ import annotations
     … +66 lines (ctrl+o to expand)

⏺ Write(webapp/app/db.py)
  ⎿  Wrote 124 lines to webapp/app/db.py
       1 """Read-only access to the source and target ``orders`` tables.
       2
       3 Everything here is best-effort: during startup/shutdown a database or table may
       4 not exist yet, which is reported as an empty result rather than an error so the
       5 poll loop never crashes.
       6 """
       7
       8 from __future__ import annotations
       9
      10 import asyncio
     … +114 lines (ctrl+o to expand)

⏺ Write(webapp/app/manager.py)
  ⎿  Wrote 320 lines to webapp/app/manager.py
      1 """DemoManager — owns the demo lifecycle, child processes, and verification.
      2
      3 Lifecycle:
      4
      5     IDLE -> STARTING_DB -> STARTING_CONSUMER -> STARTING_PRODUCER -> RUNNING
      6                                                                        |
      7     STOPPED <- VERIFYING <- STOPPING <--------------------------------- (stop)
      8
      9 Any failure transitions to ERROR with a message. ``stop`` is idempotent.
     … +315 lines (ctrl+o to expand)

⏺ Write(webapp/app/main.py)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 webapp/app/main.py
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
    1 """FastAPI entrypoint: routes, SSE stream, and a single shared poll loop.
    2
    3 Run with:  uvicorn app.main:app --port 8000   (from the webapp/ directory)
    4 """
    5
    6 from __future__ import annotations
    7
    8 import asyncio
    9 import json
   10 from contextlib import asynccontextmanager
   11 from pathlib import Path
   12
   13 from fastapi import FastAPI
   14 from fastapi.responses import HTMLResponse, JSONResponse, StreamingResponse
   15 from fastapi.staticfiles import StaticFiles
   16 from fastapi.templating import Jinja2Templates
   17 from starlette.requests import Request
   18
   19 from . import db
   20 from .config import config
   21 from .manager import State, manager
   22
   23 APP_DIR = Path(__file__).resolve().parent
   24 templates = Jinja2Templates(directory=str(APP_DIR / "templates"))
   25
   26
   27 def _sse(event: str, data: dict) -> str:
   28     return f"event: {event}\ndata: {json.dumps(data, default=str)}\n\n"
   29
   30
   31 @asynccontextmanager
   32 async def lifespan(app: FastAPI):
   33     # On server shutdown, make sure the demo is torn down (no orphans).
   34     yield
   35     if manager.snapshot["state"] not in (State.IDLE.value, State.STOPPED.value):
   36         try:
   37             await manager.stop()
   38         except Exception:  # noqa: BLE001
   39             pass
   40
   41
   42 app = FastAPI(title="WAL Demo Console", lifespan=lifespan)
   43 app.mount("/static", StaticFiles(directory=str(APP_DIR / "static")), name="static")
   44
   45
   46 @app.get("/", response_class=HTMLResponse)
   47 async def index(request: Request):
   48     return templates.TemplateResponse("index.html", {"request": request})
   49
   50
   51 @app.post("/api/start")
   52 async def api_start():
   53     if manager.snapshot["state"] not in {s.value for s in (State.IDLE, State.STOPPED, State.ERROR)
      }:
   54         return JSONResponse(
   55             {"ok": False, "state": manager.snapshot["state"], "message": "already running"},
   56             status_code=409,
   57         )
   58     # Kick off the sequence in the background; progress is streamed over /events.
   59     asyncio.create_task(manager.start())
   60     await asyncio.sleep(0)  # let the first state transition land
   61     return JSONResponse(manager.snapshot, status_code=202)
   62
   63
   64 @app.post("/api/stop")
   65 async def api_stop():
   66     result = await manager.stop()
   67     return JSONResponse(result)
   68
   69
   70 @app.get("/api/status")
   71 async def api_status():
   72     return JSONResponse(manager.snapshot)
   73
   74
   75 @app.get("/api/tables")
   76 async def api_tables():
   77     return JSONResponse(await db.read_both())
   78
   79
   80 @app.get("/events")
   81 async def events(request: Request):
   82     async def gen():
   83         # Send current status immediately on connect.
   84         yield _sse("status", {**manager.snapshot, "logs": manager.log_tails()})
       1 """Read-only access to the source and target ``orders`` tables.
       2
       3 Everything here is best-effort: during startup/shutdown a database or table may
       4 not exist yet, which is reported as an empty result rather than an error so the
       5 poll loop never crashes.
       6 """
       7
       8 from __future__ import annotations
       9
      10 import asyncio
     … +114 lines (ctrl+o to expand)

⏺ Write(webapp/app/manager.py)
  ⎿  Wrote 320 lines to webapp/app/manager.py
      1 """DemoManager — owns the demo lifecycle, child processes, and verification.
      2
      3 Lifecycle:
      4
      5     IDLE -> STARTING_DB -> STARTING_CONSUMER -> STARTING_PRODUCER -> RUNNING
      6                                                                        |
      7     STOPPED <- VERIFYING <- STOPPING <--------------------------------- (stop)
      8
      9 Any failure transitions to ERROR with a message. ``stop`` is idempotent.
     … +315 lines (ctrl+o to expand)

⏺ Write(webapp/app/main.py)
  ⎿  Wrote 110 lines to webapp/app/main.py
       1 """FastAPI entrypoint: routes, SSE stream, and a single shared poll loop.
       2
       3 Run with:  uvicorn app.main:app --port 8000   (from the webapp/ directory)
       4 """
       5
       6 from __future__ import annotations
       7
       8 import asyncio
       9 import json
      10 from contextlib import asynccontextmanager
     … +101 lines (ctrl+o to expand)

⏺ Write(webapp/app/templates/index.html)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 webapp/app/templates/index.html
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
   1 <!doctype html>
   2 <html lang="en">
   3 <head>
   4   <meta charset="utf-8" />
   5   <meta name="viewport" content="width=device-width, initial-scale=1" />
   6   <title>WAL Demo Console</title>
   7   <link rel="stylesheet" href="/static/style.css" />
   8 </head>
   9 <body>
  10   <header>
  11     <h1>PostgreSQL WAL CDC — Demo Console</h1>
  12     <div class="badges">
  13       <span id="state-badge" class="badge state-IDLE">IDLE</span>
  14       <span id="sync-badge" class="badge sync hidden"></span>
  15     </div>
  16   </header>
  17
  18   <section class="controls">
  19     <button id="btn-start">▶ Start demo</button>
  20     <button id="btn-stop" disabled>■ Stop demo</button>
  21     <span id="phase-msg" class="phase">idle</span>
  22   </section>
      1 """DemoManager — owns the demo lifecycle, child processes, and verification.
      2
      3 Lifecycle:
      4
      5     IDLE -> STARTING_DB -> STARTING_CONSUMER -> STARTING_PRODUCER -> RUNNING
      6                                                                        |
      7     STOPPED <- VERIFYING <- STOPPING <--------------------------------- (stop)
      8
      9 Any failure transitions to ERROR with a message. ``stop`` is idempotent.
     … +315 lines (ctrl+o to expand)

⏺ Write(webapp/app/main.py)
  ⎿  Wrote 110 lines to webapp/app/main.py
       1 """FastAPI entrypoint: routes, SSE stream, and a single shared poll loop.
       2
       3 Run with:  uvicorn app.main:app --port 8000   (from the webapp/ directory)
       4 """
       5
       6 from __future__ import annotations
       7
       8 import asyncio
       9 import json
      10 from contextlib import asynccontextmanager
     … +101 lines (ctrl+o to expand)

⏺ Write(webapp/app/templates/index.html)
  ⎿  Wrote 46 lines to webapp/app/templates/index.html
       1 <!doctype html>
       2 <html lang="en">
       3 <head>
       4   <meta charset="utf-8" />
       5   <meta name="viewport" content="width=device-width, initial-scale=1" />
       6   <title>WAL Demo Console</title>
       7   <link rel="stylesheet" href="/static/style.css" />
       8 </head>
       9 <body>
      10   <header>
     … +38 lines (ctrl+o to expand)

⏺ Write(webapp/app/static/style.css)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 webapp/app/static/style.css
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
    1 :root {
    2   --bg: #0f1115;
    3   --panel: #181b22;
    4   --line: #2a2f3a;
    5   --text: #e6e9ef;
    6   --muted: #8b93a7;
    7   --green: #2ea043;
    8   --amber: #d29922;
    9   --red: #f85149;
   10   --grey: #6e7681;
   11 }
   12
   13 * { box-sizing: border-box; }
   14
   15 body {
   16   margin: 0;
   17   font: 14px/1.5 ui-monospace, SFMono-Regular, Menlo, monospace;
   18   background: var(--bg);
   19   color: var(--text);
   20 }
   21
   22 header {
   23   display: flex;
   24   align-items: center;
   25   justify-content: space-between;
   26   padding: 16px 24px;
   27   border-bottom: 1px solid var(--line);
   28 }
   29
   30 h1 { font-size: 18px; margin: 0; }
   31
   32 .badges { display: flex; gap: 8px; }
   33
   34 .badge {
   35   padding: 4px 10px;
   36   border-radius: 6px;
   37   font-weight: 700;
   38   font-size: 12px;
   39   letter-spacing: 0.04em;
   40   background: var(--grey);
   41   color: #fff;
   42 }
   43
   44 .state-IDLE, .state-STOPPED { background: var(--grey); }
   45 .state-STARTING_DB, .state-STARTING_CONSUMER, .state-STARTING_PRODUCER,
   46 .state-STOPPING, .state-VERIFYING { background: var(--amber); }
   47 .state-RUNNING { background: var(--green); }
   48 .state-ERROR { background: var(--red); }
   49
   50 .sync.in-sync { background: var(--green); }
   51 .sync.out-of-sync { background: var(--red); }
   52 .hidden { display: none; }
   53
   54 .controls {
   55   display: flex;
   56   align-items: center;
   57   gap: 12px;
   58   padding: 16px 24px;
   59 }
   60
   61 button {
   62   font: inherit;
   63   font-weight: 700;
   64   padding: 8px 16px;
   65   border: 1px solid var(--line);
   66   border-radius: 6px;
   67   background: var(--panel);
   68   color: var(--text);
   69   cursor: pointer;
   70 }
   71 button:hover:not(:disabled) { border-color: var(--muted); }
   72 button:disabled { opacity: 0.4; cursor: not-allowed; }
   73
   74 .phase { color: var(--muted); }
   75
   76 .tables {
   77   display: grid;
   78   grid-template-columns: 1fr 1fr;
   79   gap: 16px;
   80   padding: 0 24px 24px;
   81 }
   82
   83 .side h2 { font-size: 14px; font-weight: 700; }
   84 .side h2 small { color: var(--muted); font-weight: 400; }
   85 .count { color: var(--muted); font-weight: 400; }
   86
       2
       3 Run with:  uvicorn app.main:app --port 8000   (from the webapp/ directory)
       4 """
       5
       6 from __future__ import annotations
       7
       8 import asyncio
       9 import json
      10 from contextlib import asynccontextmanager
     … +101 lines (ctrl+o to expand)

⏺ Write(webapp/app/templates/index.html)
  ⎿  Wrote 46 lines to webapp/app/templates/index.html
       1 <!doctype html>
       2 <html lang="en">
       3 <head>
       4   <meta charset="utf-8" />
       5   <meta name="viewport" content="width=device-width, initial-scale=1" />
       6   <title>WAL Demo Console</title>
       7   <link rel="stylesheet" href="/static/style.css" />
       8 </head>
       9 <body>
      10   <header>
     … +38 lines (ctrl+o to expand)

⏺ Write(webapp/app/static/style.css)
  ⎿  Wrote 112 lines to webapp/app/static/style.css
       1 :root {
       2   --bg: #0f1115;
       3   --panel: #181b22;
       4   --line: #2a2f3a;
       5   --text: #e6e9ef;
       6   --muted: #8b93a7;
       7   --green: #2ea043;
       8   --amber: #d29922;
       9   --red: #f85149;
      10   --grey: #6e7681;
     … +102 lines (ctrl+o to expand)

⏺ Write(webapp/app/static/app.js)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 webapp/app/static/app.js
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
    1 "use strict";
    2
    3 const $ = (id) => document.getElementById(id);
    4 const stateBadge = $("state-badge");
    5 const syncBadge = $("sync-badge");
    6 const phaseMsg = $("phase-msg");
    7 const btnStart = $("btn-start");
    8 const btnStop = $("btn-stop");
    9 const logStrip = $("log-strip");
   10
   11 const START_STATES = new Set(["IDLE", "STOPPED", "ERROR"]);
   12
   13 function setState(snap) {
   14   const state = snap.state;
   15   stateBadge.textContent = state;
   16   stateBadge.className = "badge state-" + state;
   17   phaseMsg.textContent = snap.message || "";
   18
   19   btnStart.disabled = !START_STATES.has(state);
   20   btnStop.disabled = state === "IDLE";
   21
   22   if (state !== "RUNNING") {
   23     syncBadge.classList.add("hidden");
   24   }
   25
   26   if (snap.logs) {
   27     const parts = [];
   28     if (snap.logs.consumer) parts.push("[consumer]\n" + snap.logs.consumer);
   29     if (snap.logs.producer) parts.push("[producer]\n" + snap.logs.producer);
   30     if (parts.length) logStrip.textContent = parts.join("\n\n");
   31   }
   32   if (snap.verification) {
   33     renderVerification(snap.verification);
   34   }
   35 }
   36
   37 function renderVerification(v) {
   38   const lines = [v.ok ? "✓ verified: no demo processes remain" : "⚠ stop completed with warnings:"
      ];
   39   for (const w of v.warnings || []) lines.push("  - " + w);
   40   if (v.containers && v.containers.length) lines.push("  containers: " + v.containers.join(", "));
   41   logStrip.textContent = lines.join("\n");
   42 }
   43
   44 function keyset(rows) {
   45   const s = new Set();
   46   for (const r of rows) s.add(`${r.id}|${r.total_cents}|${r.status}`);
   47   return s;
   48 }
   49
   50 function renderTable(tbodyId, rows, otherKeys) {
   51   const tbody = document.querySelector(`#${tbodyId} tbody`);
   52   tbody.innerHTML = "";
   53   for (const r of rows) {
   54     const tr = document.createElement("tr");
   55     const k = `${r.id}|${r.total_cents}|${r.status}`;
   56     if (otherKeys && !otherKeys.has(k)) tr.className = "only-here";
   57     for (const col of ["id", "total_cents", "status", "created_at"]) {
   58       const td = document.createElement("td");
   59       td.textContent = r[col] ?? "";
   60       tr.appendChild(td);
   61     }
   62     tbody.appendChild(tr);
   63   }
   64 }
   65
   66 function renderTables(data) {
   67   const srcKeys = keyset(data.source || []);
   68   const tgtKeys = keyset(data.target || []);
   69   renderTable("src-table", data.source || [], tgtKeys);
   70   renderTable("tgt-table", data.target || [], srcKeys);
   71   $("src-count").textContent = `(${data.source_count} rows)`;
   72   $("tgt-count").textContent = `(${data.target_count} rows)`;
   73
   74   syncBadge.classList.remove("hidden");
   75   if (data.in_sync) {
   76     syncBadge.textContent = "IN SYNC ✓";
   77     syncBadge.className = "badge sync in-sync";
   78   } else {
   79     syncBadge.textContent = "OUT OF SYNC ✗";
   80     syncBadge.className = "badge sync out-of-sync";
   81   }
   82 }
   83
   84 async function post(path) {
   85   const res = await fetch(path, { method: "POST" });
   86   try { return await res.json(); } catch { return {}; }
   87 }
   88
   89 btnStart.addEventListener("click", async () => {
   90   btnStart.disabled = true;
   91   await post("/api/start");
       2 <html lang="en">
       3 <head>
       4   <meta charset="utf-8" />
       5   <meta name="viewport" content="width=device-width, initial-scale=1" />
       6   <title>WAL Demo Console</title>
       7   <link rel="stylesheet" href="/static/style.css" />
       8 </head>
       9 <body>
      10   <header>
     … +38 lines (ctrl+o to expand)

⏺ Write(webapp/app/static/style.css)
  ⎿  Wrote 112 lines to webapp/app/static/style.css
       1 :root {
       2   --bg: #0f1115;
       3   --panel: #181b22;
       4   --line: #2a2f3a;
       5   --text: #e6e9ef;
       6   --muted: #8b93a7;
       7   --green: #2ea043;
       8   --amber: #d29922;
       9   --red: #f85149;
      10   --grey: #6e7681;
     … +102 lines (ctrl+o to expand)

⏺ Write(webapp/app/static/app.js)
  ⎿  Wrote 117 lines to webapp/app/static/app.js
      1 "use strict";
      2
      3 const $ = (id) => document.getElementById(id);
      4 const stateBadge = $("state-badge");
      5 const syncBadge = $("sync-badge");
      6 const phaseMsg = $("phase-msg");
      7 const btnStart = $("btn-start");
      8 const btnStop = $("btn-stop");
      9 const logStrip = $("log-strip");
     … +109 lines (ctrl+o to expand)

⏺ Write(webapp/README.md)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 webapp/README.md
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
   1 # WAL Demo Console (web app)
   2
   3 Browser console for the PostgreSQL logical-WAL CDC demo. One button starts the
   4 whole pipeline (`make up` → `make consumer` → `make producer`), one button stops
   5 it cleanly and proves no demo processes remain, and while it runs the page shows
   6 the **source** `orders` table (left) next to the **target** copy (right), updating
   7 live. See `../docs/DEMO_WEBAPP_SPEC.md` for the full specification.
   8
   9 The app only shells out to the existing `make` targets and reads the two
  10 databases — it changes nothing in the Go demo.
  11
  12 ## Requirements
  13
  14 - Python 3.11+
  15 - `docker`, `docker compose`, `make`, `go` on `PATH` (the demo's requirements)
  16 - Run from a checkout where `../Makefile` and `../docker-compose.yml` exist
  17
  18 ## Install & run
  19
  20 ```bash
  21 cd webapp
  22 python3 -m venv .venv && source .venv/bin/activate
  23 pip install -e .
  24 uvicorn app.main:app --port 8000
  25 # open http://localhost:8000
  26 ```
  27
  28 Config comes from the repo-root `.env` (same file the Makefile loads) plus the
  29 optional `DEMO_*` knobs documented in the spec (poll interval, timeouts,
  30 `DEMO_INCLUDE_CLEAN`, `DEMO_MAKE_DIR`).
  31
       1 :root {
       2   --bg: #0f1115;
       3   --panel: #181b22;
       4   --line: #2a2f3a;
       5   --text: #e6e9ef;
       6   --muted: #8b93a7;
       7   --green: #2ea043;
       8   --amber: #d29922;
       9   --red: #f85149;
      10   --grey: #6e7681;
     … +102 lines (ctrl+o to expand)

⏺ Write(webapp/app/static/app.js)
  ⎿  Wrote 117 lines to webapp/app/static/app.js
      1 "use strict";
      2
      3 const $ = (id) => document.getElementById(id);
      4 const stateBadge = $("state-badge");
      5 const syncBadge = $("sync-badge");
      6 const phaseMsg = $("phase-msg");
      7 const btnStart = $("btn-start");
      8 const btnStop = $("btn-stop");
      9 const logStrip = $("log-strip");
     … +109 lines (ctrl+o to expand)

⏺ Write(webapp/README.md)
  ⎿  Wrote 57 lines to webapp/README.md
       1 # WAL Demo Console (web app)
       2
       3 Browser console for the PostgreSQL logical-WAL CDC demo. One button starts the
       4 whole pipeline (`make up` → `make consumer` → `make producer`), one button stops
       5 it cleanly and proves no demo processes remain, and while it runs the page shows
       6 the **source** `orders` table (left) next to the **target** copy (right), updating
       7 live. See `../docs/DEMO_WEBAPP_SPEC.md` for the full specification.
       8
       9 The app only shells out to the existing `make` targets and reads the two
      10 databases — it changes nothing in the Go demo.
     … +47 lines (ctrl+o to expand)

⏺ Now verify it imports cleanly. Set up venv and check.

⏺ Bash(cd /Users/kh/devspace/fab1/webapp && python3 -m venv .venv && .venv/bin/pip install -q -e . 2>&1 |
      tail -5 && echo "---IMPORT CHECK---" && .venv/bin/python -c "…)
  ⎿  [notice] A new release of pip is available: 26.1.1 -> 26.1.2
     [notice] To update, run: /Users/kh/devspace/fab1/webapp/.venv/bin/python3.14 -m pip install --upg
     rade pip
     … +3 lines (ctrl+o to expand)

⏺ Imports clean, repo root resolved. Boot server, hit endpoints, confirm.

⏺ Bash(.venv/bin/uvicorn app.main:app --port 8011 --log-level warning &
      SRV=$!…)
  ⎿  ---STATUS---
     {
       "state": "IDLE",
     … +93 lines (ctrl+o to expand)

⏺ Status + tables endpoints work (DB-down handled gracefully as expected). Index fails — this Starlette
  version changed TemplateResponse signature. The template has no variables anyway; serve the file
  directly.

⏺ Update(app/main.py)
  ⎿  Added 2 lines, removed 3 lines
      11  from pathlib import Path
      12
      13  from fastapi import FastAPI
      14 -from fastapi.responses import HTMLResponse, JSONResponse, StreamingResponse
      14 +from fastapi.responses import FileResponse, HTMLResponse, JSONResponse, StreamingResponse
      15  from fastapi.staticfiles import StaticFiles
      16 -from fastapi.templating import Jinja2Templates
      16  from starlette.requests import Request
      17
      18  from . import db
     ...
      20  from .manager import State, manager
      21
      22  APP_DIR = Path(__file__).resolve().parent
      24 -templates = Jinja2Templates(directory=str(APP_DIR / "templates"))
      23 +INDEX_HTML = APP_DIR / "templates" / "index.html"
      24
      25
      26  def _sse(event: str, data: dict) -> str:

⏺ Update(app/main.py)
  ⎿  Added 2 lines, removed 2 lines
      43
      44
      45  @app.get("/", response_class=HTMLResponse)
      46 -async def index(request: Request):
      47 -    return templates.TemplateResponse("index.html", {"request": request})
      46 +async def index():
      47 +    return FileResponse(INDEX_HTML)
      48
      49
      50  @app.post("/api/start")

⏺ Update(pyproject.toml)
  ⎿  Removed 1 line
       7      "fastapi>=0.110",
       8      "uvicorn[standard]>=0.29",
       9      "psycopg[binary]>=3.1",
      10 -    "jinja2>=3.1",
      10      "python-dotenv>=1.0",
      11  ]
      12

⏺ Bash(.venv/bin/uvicorn app.main:app --port 8012 --log-level warning &
      SRV=$!…)
  ⎿  index HTTP: 200
     title line: <title>WAL Demo Console</title>
     css HTTP: 200
     … +19 lines (ctrl+o to expand)

⏺ Start triggered a real make up (docker's available). Server killed mid-startup — check for leftover
  containers and clean up.

⏺ Bash(cd /Users/kh/devspace/fab1 && docker ps -a --filter name=wal_demo --format '{{.Names}}:
      {{.Status}}'; echo "---"; pgrep -fl 'consumer|producer|make up' | grep -…)
  ⎿  ---
     55449 /Applications/Xcode.app/Contents/Developer/usr/bin/make up

⏺ Stray make up orphaned (the thread subprocess survived the server kill). Kill it and tear down.

⏺ Bash(kill 55449 2>/dev/null; pkill -f 'docker compose up' 2>/dev/null; sleep 2; make down >/dev/null
      2>&1; echo "containers:"; docker ps -a --filter name=wal_demo --…)
  ⎿  containers:
     procs:
     clean

⏺ Clean. Now add ignores for the venv and run dir so they don't get committed.

  Read 1 file (ctrl+o to expand)

⏺ Update(.gitignore)
  ⎿  Added 6 lines
       3  /consumer
       4  *.exe
       5  .DS_Store
       6 +
       7 +# webapp
       8 +webapp/.venv/
       9 +.demo-run/
      10 +__pycache__/
      11 +*.egg-info/

⏺ Scaffold complete and smoke-tested. webapp/:

  pyproject.toml        fastapi · uvicorn · psycopg[binary] · python-dotenv
  README.md
  app/
    config.py    env load (finds repo root by walking up to Makefile)
    db.py        psycopg reads of source+target, slot-active gate, in_sync compare
    manager.py   DemoManager — state machine, process-group lifecycle, verification
    main.py      FastAPI routes + SSE + shared poll loop, teardown on shutdown
    templates/index.html
    static/app.js · static/style.css

  Verified working:
  - Imports clean, repo root resolves to /Users/kh/devspace/fab1.
  - /, /static/* → 200; /api/status, /api/tables → correct JSON.
  - DB-down handled gracefully (empty tables + error string, no crash).
  - /api/start kicks the sequence, transitions to STARTING_DB.

  Fixed mid-build: this Starlette version broke the old TemplateResponse(name, {...}) form (TypeError:
  tuple as dict key). Template has no vars → swapped to FileResponse, dropped jinja2 dep.

  Cleanup: test triggered a real make up + orphaned the make thread when I killed the server. Killed it,
  make down, verified no containers/procs. Added .venv/, .demo-run/, __pycache__/ to .gitignore.

  Not yet tested: the full live start → RUNNING → stop cycle against running databases — needs the real
  stack up (~minute). Endpoints, failure path, and process plumbing are exercised; the end-to-end
  replication view isn't.

  Design notes honoring the demo's footguns:
  - Producer gated on pg_replication_slots.active, not a sleep.
  - Each service start_new_session=True → killpg the whole group (go-run orphan fix).
  - Stop = SIGINT producer, SIGINT consumer (drops slot), make down, then verify (containers + pgrep
  fallback + slot check) → returns ok + warnings.

  One caveat surfaced by testing: if uvicorn is hard-killed during make up, that blocking thread isn't
  tracked — orphaned make. Normal Stop/ctrl-c shutdown is fine (lifespan runs manager.stop()). Want me to
  spin up the stack and run the real end-to-end cycle, or harden that mid-make up kill case?

✻ Crunched for 4m 21s

❯ harden that mid-make up kill case

⏺ The fix: make up/make down run via subprocess.run in a thread — untracked, so an in-flight make survives
  a server kill. I'll launch blocking make in its own process group, track the handle, track the start
  task, and have stop() (called by the shutdown hook) cancel the start task and kill any in-flight make
  group.

  Read 1 file (ctrl+o to expand)

⏺ Now the edits. First, the __init__ to add tracking fields:

  Read 1 file (ctrl+o to expand)

⏺ Update(webapp/app/manager.py)
  ⎿  Added 5 lines
      81          self.producer = Service("producer")
      82          # Notified on every state change so the SSE stream can push promptly.
      83          self.changed = asyncio.Event()
      84 +        # In-flight blocking `make` (up/down/clean), tracked so it can be killed
      85 +        # if the server shuts down mid-run; and the background start task, so a
      86 +        # stop arriving during startup can cancel it.
      87 +        self._make_proc: subprocess.Popen | None = None
      88 +        self._start_task: asyncio.Task | None = None
      89
      90      # ---- state helpers -------------------------------------------------
      91

⏺ Now replace _run_make with a tracked, killable async version:

⏺ Update(webapp/app/manager.py)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Edit file
 webapp/app/manager.py
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 109
 110      # ---- subprocess plumbing ------------------------------------------
 111
 112 -    def _run_make(self, target: str, timeout: int | None = None) -> subprocess.CompletedProcess:
 113 -        """Run a blocking make target in the repo root."""
 114 -        return subprocess.run(
 112 +    async def _run_make(self, target: str, timeout: int | None = None) -> subprocess.CompletedProcess
     +:
 113 +        """Run a blocking make target, tracked so it can be killed on shutdown.
 114 +
 115 +        Launched in its own session (process group) and recorded in
 116 +        ``self._make_proc`` so ``_kill_make`` can tear down the whole
 117 +        ``make`` -> ``docker compose`` tree if the server stops mid-run.
 118 +        """
 119 +        proc = subprocess.Popen(
 120              ["make", target],
 121              cwd=config.repo_root,
 117 -            capture_output=True,
 122 +            stdout=subprocess.PIPE,
 123 +            stderr=subprocess.PIPE,

  Read 1 file (ctrl+o to expand)

⏺ Now the edits. First, the __init__ to add tracking fields:

  Read 1 file (ctrl+o to expand)

⏺ Update(webapp/app/manager.py)
  ⎿  Added 5 lines
      81          self.producer = Service("producer")
      82          # Notified on every state change so the SSE stream can push promptly.
      83          self.changed = asyncio.Event()
      84 +        # In-flight blocking `make` (up/down/clean), tracked so it can be killed
      85 +        # if the server shuts down mid-run; and the background start task, so a
      86 +        # stop arriving during startup can cancel it.
      87 +        self._make_proc: subprocess.Popen | None = None
      88 +        self._start_task: asyncio.Task | None = None
      89
      90      # ---- state helpers -------------------------------------------------
      91

⏺ Now replace _run_make with a tracked, killable async version:

⏺ Update(webapp/app/manager.py)
  ⎿  Added 30 lines, removed 5 lines
      109
      110      # ---- subprocess plumbing ------------------------------------------
      111
      112 -    def _run_make(self, target: str, timeout: int | None = None) -> subprocess.CompletedP
          -rocess:
      113 -        """Run a blocking make target in the repo root."""
      114 -        return subprocess.run(
      112 +    async def _run_make(self, target: str, timeout: int | None = None) -> subprocess.Comp
          +letedProcess:
      113 +        """Run a blocking make target, tracked so it can be killed on shutdown.
      114 +
      115 +        Launched in its own session (process group) and recorded in
      116 +        ``self._make_proc`` so ``_kill_make`` can tear down the whole
      117 +        ``make`` -> ``docker compose`` tree if the server stops mid-run.
      118 +        """
      119 +        proc = subprocess.Popen(
      120              ["make", target],
      121              cwd=config.repo_root,
      117 -            capture_output=True,
      122 +            stdout=subprocess.PIPE,
      123 +            stderr=subprocess.PIPE,
      124              text=True,
      119 -            timeout=timeout,
      125 +            start_new_session=True,
      126          )
      127 +        self._make_proc = proc
      128 +        try:
      129 +            out, err = await asyncio.to_thread(proc.communicate, timeout=timeout)
      130 +            return subprocess.CompletedProcess(proc.args, proc.returncode, out, err)
      131 +        except subprocess.TimeoutExpired:
      132 +            self._kill_make()
      133 +            raise
      134 +        finally:
      135 +            self._make_proc = None
      136
      137 +    def _kill_make(self) -> None:
      138 +        """Kill an in-flight blocking make (and its docker compose child group)."""
      139 +        p = self._make_proc
      140 +        if p is None or p.poll() is not None:
      141 +            return
      142 +        try:
      143 +            os.killpg(os.getpgid(p.pid), signal.SIGTERM)
      144 +        except (ProcessLookupError, PermissionError):
      145 +            pass
      146 +
      147      def _launch_service(self, svc: Service, target: str) -> None:
      148          RUN_DIR.mkdir(exist_ok=True)
      149          svc.log_path = RUN_DIR / f"{svc.name}.log"

⏺ Now update the two call sites (they used asyncio.to_thread(self._run_make, ...); now it's directly
  awaitable):

⏺ Update(webapp/app/manager.py)
  ⎿  Added 1 line, removed 1 line
      206      async def _do_start(self) -> None:
      207          # 1. Databases (blocks on healthchecks via `make up` -> `make wait`).
      208          self._set(State.STARTING_DB, "starting databases (make up)…")
      209 -        up = await asyncio.to_thread(self._run_make, "up", 180)
      209 +        up = await self._run_make("up", 180)
      210          if up.returncode != 0:
      211              raise RuntimeError(f"make up failed: {up.stderr.strip() or up.stdout.strip()}
           ")
      212

  Read 1 file (ctrl+o to expand)

⏺ Now wire start-task tracking + cancellation handling into start(), and make stop() cancel it and kill
  in-flight make:

⏺ Update(webapp/app/manager.py)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
      148          RUN_DIR.mkdir(exist_ok=True)
      149          svc.log_path = RUN_DIR / f"{svc.name}.log"

⏺ Now update the two call sites (they used asyncio.to_thread(self._run_make, ...); now it's directly
  awaitable):

⏺ Update(webapp/app/manager.py)
  ⎿  Added 1 line, removed 1 line
      206      async def _do_start(self) -> None:
      207          # 1. Databases (blocks on healthchecks via `make up` -> `make wait`).
      208          self._set(State.STARTING_DB, "starting databases (make up)…")
      209 -        up = await asyncio.to_thread(self._run_make, "up", 180)
      209 +        up = await self._run_make("up", 180)
      210          if up.returncode != 0:
      211              raise RuntimeError(f"make up failed: {up.stderr.strip() or up.stdout.strip()}
           ")
      212

  Read 1 file (ctrl+o to expand)

⏺ Now wire start-task tracking + cancellation handling into start(), and make stop() cancel it and kill
  in-flight make:

⏺ Update(webapp/app/manager.py)
  ⎿  Added 9 lines
      194                          "message": f"cannot start from {self._state.state.value}"}
      195              self._set(State.STARTING_DB, "starting databases (make up)…")
      196
      197 +        # Record this task so a stop arriving mid-startup can cancel it.
      198 +        self._start_task = asyncio.current_task()
      199          # Run the heavy lifting outside the lock so the SSE stream keeps flowing,
      200          # but guard re-entry with a simple state check.
      201          try:
      202              await self._do_start()
      203              return {"ok": True, "state": self._state.state.value, "message": self._state.
           message}
      204 +        except asyncio.CancelledError:
      205 +            # stop() cancelled startup; it will signal/clean any launched procs
      206 +            # and any in-flight `make`. Don't mark ERROR — stop owns the state now.
      207 +            self._kill_make()
      208 +            raise
      209          except Exception as exc:  # noqa: BLE001
      210              self._set(State.ERROR, f"start failed: {exc}")
      211              return {"ok": False, "state": State.ERROR.value, "message": str(exc)}
      212 +        finally:
      213 +            self._start_task = None
      214
      215      async def _do_start(self) -> None:
      216          # 1. Databases (blocks on healthchecks via `make up` -> `make wait`).

⏺ Update(webapp/app/manager.py)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Edit file
 webapp/app/manager.py
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 253      # ---- stop ----------------------------------------------------------
 254
 255      async def stop(self) -> dict:
 256 +        # Cancel an in-flight start (e.g. server shutting down mid `make up`) and
      196
      197 +        # Record this task so a stop arriving mid-startup can cancel it.
      198 +        self._start_task = asyncio.current_task()
      199          # Run the heavy lifting outside the lock so the SSE stream keeps flowing,
      200          # but guard re-entry with a simple state check.
      201          try:
      202              await self._do_start()
      203              return {"ok": True, "state": self._state.state.value, "message": self._state.
           message}
      204 +        except asyncio.CancelledError:
      205 +            # stop() cancelled startup; it will signal/clean any launched procs
      206 +            # and any in-flight `make`. Don't mark ERROR — stop owns the state now.
      207 +            self._kill_make()
      208 +            raise
      209          except Exception as exc:  # noqa: BLE001
      210              self._set(State.ERROR, f"start failed: {exc}")
      211              return {"ok": False, "state": State.ERROR.value, "message": str(exc)}
      212 +        finally:
      213 +            self._start_task = None
      214
      215      async def _do_start(self) -> None:
      216          # 1. Databases (blocks on healthchecks via `make up` -> `make wait`).

⏺ Update(webapp/app/manager.py)
  ⎿  Added 16 lines, removed 1 line
      253      # ---- stop ----------------------------------------------------------
      254
      255      async def stop(self) -> dict:
      256 +        # Cancel an in-flight start (e.g. server shutting down mid `make up`) and
      257 +        # kill any blocking make it left running, before acquiring the lock —
      258 +        # start() holds the lock only briefly, but its background task may be
      259 +        # awaiting `make up`, which we must interrupt to make progress.
      260 +        task = self._start_task
      261 +        if task is not None and not task.done():
      262 +            self._kill_make()
      263 +            task.cancel()
      264 +            try:
      265 +                await task
      266 +            except (asyncio.CancelledError, Exception):  # noqa: BLE001
      267 +                pass
      268 +        # Belt and braces: kill any make still in flight from any path.
      269 +        self._kill_make()
      270 +
      271          async with self._lock:
      272              self._set(State.STOPPING, "stopping demo services…")
      273
     ...
      280
      281          self._set(State.STOPPING, "tearing down containers (make down)…")
      282          teardown = "clean" if config.include_clean else "down"
      268 -        down = await asyncio.to_thread(self._run_make, teardown, 120)
      283 +        down = await self._run_make(teardown, 120)
      284
      285          self._set(State.VERIFYING, "verifying no demo processes remain…")
      286          verification = await self._verify(consumer_graceful, down)

⏺ Imports + a real mid-make up cancellation test. This exercises exactly the hardened path: kick start,
  interrupt during make up, confirm clean.

⏺ Bash(cd /Users/kh/devspace/fab1/webapp && .venv/bin/python -c "import ast;
      ast.parse(open('app/manager.py').read()); print('syntax OK')" && .venv/bin/python -c "from…)
  ⎿  syntax OK
     import OK

⏺ Bash(cat > /tmp/test_kill.py <<'PY'
      import asyncio, subprocess…)
  ⎿  Waiting…

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Bash command

   cat > /tmp/test_kill.py <<'PY'
   import asyncio, subprocess
   from app.manager import manager, State

   async def main():
       # Kick off start; it will begin `make up` (real docker).
       t = asyncio.create_task(manager.start())
       # Wait until we're in STARTING_DB with a tracked make proc.
      271          async with self._lock:
      272              self._set(State.STOPPING, "stopping demo services…")
      273
     ...
      280
      281          self._set(State.STOPPING, "tearing down containers (make down)…")
      282          teardown = "clean" if config.include_clean else "down"
      268 -        down = await asyncio.to_thread(self._run_make, teardown, 120)
      283 +        down = await self._run_make(teardown, 120)
      284
      285          self._set(State.VERIFYING, "verifying no demo processes remain…")
      286          verification = await self._verify(consumer_graceful, down)

⏺ Imports + a real mid-make up cancellation test. This exercises exactly the hardened path: kick start,
  interrupt during make up, confirm clean.

⏺ Bash(cd /Users/kh/devspace/fab1/webapp && .venv/bin/python -c "import ast;
      ast.parse(open('app/manager.py').read()); print('syntax OK')" && .venv/bin/python -c "from…)
  ⎿  syntax OK
     import OK

⏺ Bash(cat > /tmp/test_kill.py <<'PY'
      import asyncio, subprocess…)
  ⎿  phase: STARTING_DB make_proc: True
     calling stop() mid-make-up...
     stop verification ok: True
     … +5 lines (ctrl+o to expand)

⏺ Hardening verified. Clean up temp test.

⏺ Bash(rm -f /tmp/test_kill.py; cd /Users/kh/devspace/fab1 && rm -rf .demo-run; echo "cleaned")
  ⎿  cleaned

⏺ Hardened and verified.

  Changes in manager.py:
  - _run_make rewritten — blocking make (up/down/clean) now launches via Popen(start_new_session=True) and
  is recorded in self._make_proc, instead of an untracked subprocess.run in a thread.
  - _kill_make() — SIGTERMs the make→docker-compose process group.
  - start() records its task in self._start_task; on CancelledError it kills in-flight make and re-raises
  (no false ERROR state).
  - stop() first cancels a running start task and kills any in-flight make before taking the lock, so a
  stop arriving mid-make up interrupts it, then proceeds to its normal teardown + verify.

  The shutdown hook (lifespan) already calls manager.stop(), so a server ctrl-c during make up now flows
  through this path.

  Test (real docker): kicked start, waited until STARTING_DB with a live make proc, called stop() mid-make
  up:
  phase: STARTING_DB  make_proc: True
  calling stop() mid-make-up...
  stop verification ok: True   warnings: []
  start task cancelled cleanly
  === leftover check ===  no stray procs, no containers

  Before the fix that make up would have outlived the server. Now it's tracked, cancelled, killed, and
  verified clean.

✻ Cogitated for 2m 5s

❯ draft user guide to running this demo

⏺ User guide covering both paths — CLI make and the web console. Write to docs/.

⏺ Write(docs/USER_GUIDE.md)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
 Create file
 docs/USER_GUIDE.md
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
    1 # User Guide — Running the PostgreSQL WAL CDC Demo
    2
    3 This guide walks you through running the demo two ways:
    4
    5 - **A — the command line** (`make` targets): the raw, transparent path. You watch
    6   the consumer decode WAL in your terminal.
    7 - **B — the web console** (`webapp/`): one **Start** button brings the whole
    8   pipeline up, one **Stop** button shuts it down cleanly, and the browser shows
    9   the source and target tables side by side, updating live.
   10
   11 Both drive the same underlying demo: a producer changes an `orders` table on a
   12 **source** database; a consumer streams the source's write-ahead log, decodes the
   13 row changes, and replays them onto a copy in a **target** database. For the full
   14 "why", read [`NARRATIVE.md`](NARRATIVE.md); for the web app's design, see
   15 [`DEMO_WEBAPP_SPEC.md`](DEMO_WEBAPP_SPEC.md).
   16
   17 ---
   18
   19 ## 1. Prerequisites
   20
   21 | Tool | Why | Check |
   22 |------|-----|-------|
   23 | **Docker** + Docker Compose | runs the two Postgres instances | `docker ps` |
   24 | **Go 1.22+** | builds/runs the producer + consumer | `go version` |
   25 | **make** | the entry point for every action | `make --version` |
   26 | **Python 3.11+** | only for path B (web console) | `python3 --version` |
   27
   28 Docker must be **running** before you start. The demo uses host ports **5433**
   29 (source) and **5434** (target); **5432** is left free for any local Postgres.
   30
   31 ### One-time setup
   32
   33 ```bash
   34 cd /Users/kh/devspace/fab1
   35 make env        # copies .env.example -> .env (DSNs, slot/publication names)
   36 ```
   37
   38 The defaults in `.env` work out of the box. You only edit it if you change ports
   39 or credentials.
   40
   41 ---
   42
   43 ## 2. The golden rule
   44
   45 > **Start the consumer before the producer.**
   46
   47 A replication slot does **not** back-fill — it streams only changes written
   48 *after* it was created. The consumer is what creates the slot, so if the producer
   49 writes first those early rows are missed and the two tables never fully agree.
   50 Both paths below enforce this order (the web console even waits for the slot to go
   51 active before launching the producer).
   52
   53 ---
   54
   55 ## 3. Path A — command line
   56
   57 You'll use a few terminals. Run everything from the repo root.
   58
   59 ### Step 1 — start the databases
   60
   61 ```bash
   62 make up
   63 ```
   64
   65 Starts both Postgres containers and blocks until both healthchecks pass
   66 (`postgres healthy (source + target)`).
   67
   68 ### Step 2 — start the consumer (terminal 1)
   69
   70 ```bash
   71 make consumer
   72 ```
   73
   74 It ensures the publication + replication slot on the source, ensures the target
   75 `orders` table, then begins streaming. It will sit quietly — the target is empty
   76 until the producer makes changes. Leave it running.
   77
   78 ### Step 3 — start the producer (terminal 2)
   79
   80 ```bash
   81 make producer
   82 ```
   83
   84 Every ~2 seconds it makes a random `INSERT` / `UPDATE` / `DELETE` on the source.
   85 Back in terminal 1 you'll see the consumer apply each one:
   86
   87 ```
   88 applied INSERT orders id=1
   89 applied UPDATE orders id=1
   90 applied DELETE orders id=2
   91 ```
   92
   93 ### Step 4 — watch them stay in sync (terminal 3)
   94
   95 ```bash
   96 make show     # prints both orders tables side by side
   97 make diff     # IN SYNC ✓  when the target matches the source
   98 ```
   99
  100 Run `make diff` a few times while the producer runs — brief `OUT OF SYNC ✗`
  101 moments during a burst of changes are normal; it settles back to `IN SYNC ✓`.
  102
  103 ### Step 5 — shut down cleanly
  104
  105 Order matters here too:
  106
  107 ```
  108 # terminal 2: ctrl-c  -> stops the producer
  109 # terminal 1: ctrl-c  -> consumer drops its replication slot, then exits
  110 make down              # stop both containers (keeps data volumes)
  111 ```
  112
  113 **Press ctrl-c in the consumer terminal — do not kill it any other way.** The
  114 graceful shutdown is what drops the slot; an abandoned slot retains WAL on the
  115 source forever (see §6). `make clean` instead of `make down` also wipes the data
  116 volumes.
  117
  118 ---
  119
  120 ## 4. Path B — web console
  121
  122 A browser UI that runs all of the above for you and shows the two tables live.
  123
  124 ### Step 1 — install (one time)
  125
  126 ```bash
  127 cd /Users/kh/devspace/fab1/webapp
  128 python3 -m venv .venv
  129 source .venv/bin/activate
  130 pip install -e .
  131 ```
  132
  133 ### Step 2 — launch the console
  134
  135 ```bash
  136 uvicorn app.main:app --port 8000
  137 # open http://localhost:8000
  138 ```
  139
  140 (Run it from the `webapp/` directory; it finds the repo root automatically and
  141 reads the same `.env`.)
  142
  143 ### Step 3 — drive the demo
  144
  145 1. Click **▶ Start demo**. The status badge walks through
  146    `STARTING_DB → STARTING_CONSUMER → (waiting for slot) → STARTING_PRODUCER →
  147    RUNNING`. Under the hood it runs `make up`, launches the consumer, **waits for
  148    the replication slot to go active**, then launches the producer — so the golden
  149    rule (§2) is enforced for you.
  150 2. Once **RUNNING**, the page shows **SOURCE (5433)** on the left and **TARGET
  151    (5434)** on the right, refreshing about once a second, with an **IN SYNC ✓ /
  152    OUT OF SYNC ✗** badge. Rows that exist on only one side are highlighted —
  153    that's replication lag you can watch close in real time.
  154 3. Click **■ Stop demo** when done. It stops the producer, stops the consumer
  155    gracefully (so the slot is dropped), tears down the containers, and then
  156    **verifies** nothing is left running. The log strip shows the result:
  157
  158    ```
  159    ✓ verified: no demo processes remain
  160    ```
  161
  162    If anything lingered, it shows `⚠ stop completed with warnings:` and names
  163    exactly what (a container, a stray process, or an orphaned slot) and how to fix
  164    it.
  165
  166 Quitting the server (ctrl-c on uvicorn) also tears the demo down — it won't leave
  167 the demo running.
  168
  169 ### Which path should I use?
  170
  171 - **Command line** when you want to *see the mechanism* — the consumer printing
  172   each decoded change is the whole point of the demo.
  173 - **Web console** when you want a clean **start / watch / stop** experience and a
  174   live visual of the two tables converging.
  175
  176 ---
  177
  178 ## 5. What "working" looks like
  179
  180 - The consumer logs `applied INSERT/UPDATE/DELETE orders id=N` as the producer runs.
  181 - `make diff` (or the console badge) reports **IN SYNC ✓** when changes settle.
  182 - `make slots` shows one slot, `active = t`, while the consumer is connected.
  183 - After a clean stop: no `wal_demo_*` containers, no leftover slot, no stray Go
  184   processes. (The web console checks all of this for you.)
  185
  186 ---
  187
  188 ## 6. Troubleshooting
  189
  190 **`make diff` shows rows out of sync that never converge.**
  191 You probably started the producer before the consumer, so the slot missed the
  192 first rows (§2). Stop everything, `make clean` to wipe volumes, and start over
  193 consumer-first. (The web console prevents this.)
  194
  195 **A consumer died without ctrl-c and now WAL is piling up.**
  196 An abandoned slot retains WAL on the source forever and will eventually fill the
  197 disk — the most dangerous gotcha. Inspect and rescue:
  198
  199 ```bash
  200 make slots        # list slots; a stale one shows active = f
  201 make drop-slot    # force-drop it
  202 ```
  203
  204 **`make consumer` exits immediately / slot never goes active.**
  205 Usually one of: `wal_level` not `logical` on the source (handled by compose flags
  206 — make sure you're using this repo's `docker-compose.yml`), or the replication DSN
  207 missing `replication=database`. Check `PG_SOURCE_REPL_DSN` in `.env`.
  208
  209 **"port is already allocated" on `make up`.**
  210 Something is on 5433 or 5434. Stop it, or change the host ports in
  211 `docker-compose.yml` and the matching DSNs in `.env`.
  212
  213 **I killed the consumer with `kill`/`go run … &` and it's still running.**
  214 `go run` is a wrapper; killing it leaves the compiled child (holding the slot)
  215 alive. Find and kill the whole tree, or just use ctrl-c next time:
  216
  217 ```bash
  218 pgrep -fl 'cmd/consumer|cmd/producer'   # find stray binaries
  219 make drop-slot                          # then clean up the slot
  220 ```
  221
  - start() records its task in self._start_task; on CancelledError it kills in-flight make and re-raises
  (no false ERROR state).
  - stop() first cancels a running start task and kills any in-flight make before taking the lock, so a
  stop arriving mid-make up interrupts it, then proceeds to its normal teardown + verify.

  The shutdown hook (lifespan) already calls manager.stop(), so a server ctrl-c during make up now flows
  through this path.

  Test (real docker): kicked start, waited until STARTING_DB with a live make proc, called stop() mid-make
  up:
  phase: STARTING_DB  make_proc: True
  calling stop() mid-make-up...
  stop verification ok: True   warnings: []
  start task cancelled cleanly
  === leftover check ===  no stray procs, no containers

  Before the fix that make up would have outlived the server. Now it's tracked, cancelled, killed, and
  verified clean.

✻ Cogitated for 2m 5s

❯ draft user guide to running this demo

⏺ User guide covering both paths — CLI make and the web console. Write to docs/.

⏺ Write(docs/USER_GUIDE.md)
  ⎿  Wrote 247 lines to docs/USER_GUIDE.md
      1 # User Guide — Running the PostgreSQL WAL CDC Demo
      2
      3 This guide walks you through running the demo two ways:
      4
      5 - **A — the command line** (`make` targets): the raw, transparent path. You watch
      6   the consumer decode WAL in your terminal.
      7 - **B — the web console** (`webapp/`): one **Start** button brings the whole
      8   pipeline up, one **Stop** button shuts it down cleanly, and the browser shows
      9   the source and target tables side by side, updating live.
     … +237 lines (ctrl+o to expand)

⏺ User guide → docs/USER_GUIDE.md. Covers both paths:

  - §1 Prerequisites — Docker/Go/make (+ Python for the console), ports 5433/5434, make env.
  - §2 The golden rule — consumer before producer (slot doesn't back-fill), called out up front since it's
  the #1 way to break the demo.
  - §3 Path A — CLI — terminal-by-terminal: up → consumer → producer → show/diff → ctrl-c order → down.
  Stresses ctrl-c the consumer (graceful slot drop).
  - §4 Path B — web console — venv install, uvicorn, Start/watch/Stop, verification output.
  - §5 What "working" looks like, §6 Troubleshooting (out-of-sync, orphaned slot, wal_level, port clash,
  go-run orphan), §7 command reference.

  Troubleshooting maps each symptom to the NARRATIVE §7 gotchas, with the rescue command (make slots / make
  drop-slot). Both paths cross-link to NARRATIVE and the webapp spec.

✻ Brewed for 52s

❯ run the full demo end to end

⏺ Running it end-to-end through the web console — exercises the whole stack. Pre-check clean, then boot the
  server.

⏺ Bash(docker ps -a --filter name=wal_demo --format '{{.Names}}' || true; echo "---"; docker info
      >/dev/null 2>&1 && echo "docker up" || echo "docker DOWN")
  ⎿  ---
     docker up

⏺ Bash(cd /Users/kh/devspace/fab1/webapp && .venv/bin/uvicorn app.main:app --port 8000 --log-level warning
      > /tmp/wal_uvicorn.log 2>&1 &
      echo "uvicorn pid $!"…)
  ⎿  Running in the background (↓ to manage)

  Read 1 file (ctrl+o to expand)

⏺ Background command "Boot uvicorn server background" completed (exit code 0)

⏺ Server responded IDLE. Check uvicorn (pid 55758) survived the wrapper exit.

⏺ Bash(curl -s -o /dev/null -w '%{http_code}' localhost:8000/api/status && echo " - alive" || echo "dead")
  ⎿  200 - alive

⏺ Server alive. Now Start demo via the API, then watch it progress to RUNNING.

⏺ Bash(echo "=== POST /api/start ==="; curl -s -X POST localhost:8000/api/start; echo
      echo "=== polling status until RUNNING (max ~120s) ==="…)
  ⎿  === POST /api/start ===
     {
       "state": "STARTING_DB",
     … +13 lines (ctrl+o to expand)

⏺ Full startup sequence worked: DB → consumer → slot-active gate → RUNNING. Now watch the live tables
  converge.

⏺ Bash(for i in 1 2 3 4 5; do
        t=$(curl -s localhost:8000/api/tables)…)
  ⎿  [1] source=33 rows  target=33 rows  in_sync=
     [2] source=34 rows  target=34 rows  in_sync=
     [3] source=35 rows  target=35 rows  in_sync=
     … +3 lines (ctrl+o to expand)

⏺ Counts track together (33→34→35→34→34) — live replication confirmed. Let me get a clean sync read +
  actual rows.

⏺ Bash(curl -s localhost:8000/api/tables | python3 -c "
      import sys,json…)
  ⎿  in_sync: True | source: 35 rows | target: 35 rows
     source available: True | target available: True
     first 3 source rows: [{'id': 19, 'total_cents': 3389, 'status': 'paid', 'created_at': '2026-06-10
     … +9 lines (ctrl+o to expand)

⏺ In sync — source and target identical row-for-row, independent make diff agrees. (Note: both data volumes
  persisted from the earlier CLI run, so the tables began this run already matching and continued in sync;
  the live counts moving together prove replication is actively flowing.)

  Now the Stop demo path — graceful shutdown + verification.

⏺ Bash(echo "=== POST /api/stop ==="; curl -s -X POST localhost:8000/api/stop | python3 -m json.tool
      echo "=== independent leftover check ==="…)
  ⎿  === POST /api/stop ===
     {
         "state": "STOPPED",
     … +10 lines (ctrl+o to expand)

⏺ Clean stop verified: ok: true, no containers, no processes, slot_present: null (source torn down, slot
  gone with it). Independent check agrees. Now shut down the console server.

⏺ Bash(kill 55758 2>/dev/null; sleep 1
      curl -s -o /dev/null -w '%{http_code}' localhost:8000/api/status 2>/dev/null && echo " still up" ||
      echo "server stopped"…)
  ⎿  000server stopped
     === final state ===
     nothing demo-related running

⏺ End-to-end run complete through the web console. Full cycle:

  ┌─────────────┬──────────────────────────────────────────────────────────────────────────────────────┐
  │    Phase    │                                        Result                                        │
  ├─────────────┼──────────────────────────────────────────────────────────────────────────────────────┤
  │ Start       │ STARTING_DB → STARTING_CONSUMER (waiting for slot) → RUNNING — slot-active gate      │
  │             │ worked, producer launched only after the slot went live                              │
  ├─────────────┼──────────────────────────────────────────────────────────────────────────────────────┤
  │ Running     │ source/target counts tracked together (33→34→35→34→34); in_sync: true; independent   │
  │             │ make diff → IN SYNC ✓; rows identical source vs target                               │
  ├─────────────┼──────────────────────────────────────────────────────────────────────────────────────┤
  │ Stop        │ graceful: producer + consumer stopped, make down, verification ok: true — no         │
  │             │ containers, no processes, no orphaned slot                                           │
  ├─────────────┼──────────────────────────────────────────────────────────────────────────────────────┤
  │ Server      │ uvicorn killed, nothing demo-related left running                                    │
  │ shutdown    │                                                                                      │
  └─────────────┴──────────────────────────────────────────────────────────────────────────────────────┘

  Everything I built works against the real stack: the process-group lifecycle, the slot-active gate, the
  live side-by-side table feed, and the verified clean stop.

  One honest caveat about this particular run: both Postgres data volumes persisted from your earlier CLI
  session (make down keeps volumes), so the tables started already in sync rather than from empty.
  Replication was genuinely flowing — the moving counts and live IN SYNC ✓ prove that — but for a
  from-scratch demonstration (empty → built entirely from WAL) you'd want make clean first. Want me to
  rerun from a wiped state to show the tables building from zero?

✻ Cooked for 1m 56s

❯ give the user an option to wipe clean or not at demo start

⏺ Adding a "start fresh" wipe option. Three edits: manager, API, UI.

  Read 1 file (ctrl+o to expand)

⏺ Update(webapp/app/manager.py)

───────────────────────────────────────────────────────────────────────────────────────────────────────────
  ├─────────────┼──────────────────────────────────────────────────────────────────────────────────────┤
  │ Stop        │ graceful: producer + consumer stopped, make down, verification ok: true — no         │
  │             │ containers, no processes, no orphaned slot                                           │
  ├─────────────┼──────────────────────────────────────────────────────────────────────────────────────┤
  │ Server      │ uvicorn killed, nothing demo-related left running                                    │
  │ shutdown    │                                                                                      │
  └─────────────┴──────────────────────────────────────────────────────────────────────────────────────┘

  Everything I built works against the real stack: the process-group lifecycle, the slot-active gate, the
  live side-by-side table feed, and the verified clean stop.

  One honest caveat about this particular run: both Postgres data volumes persisted from your earlier CLI
  session (make down keeps volumes), so the tables started already in sync rather than from empty.
  Replication was genuinely flowing — the moving counts and live IN SYNC ✓ prove that — but for a
  from-scratch demonstration (empty → built entirely from WAL) you'd want make clean first. Want me to
  rerun from a wiped state to show the tables building from zero?

✻ Cooked for 1m 56s

❯ give the user an option to wipe clean or not at demo start

⏺ Adding a "start fresh" wipe option. Three edits: manager, API, UI.

  Read 1 file (ctrl+o to expand)

⏺ Update(webapp/app/manager.py)
  ⎿  Added 4 lines, removed 3 lines
      187
      188      # ---- start ---------------------------------------------------------
      189
      190 -    async def start(self) -> dict:
      190 +    async def start(self, wipe: bool = False) -> dict:
      191          async with self._lock:
      192              if self._state.state not in START_ALLOWED_FROM:
      193                  return {"ok": False, "state": self._state.state.value,
      194                          "message": f"cannot start from {self._state.state.value}"}
      195 -            self._set(State.STARTING_DB, "starting databases (make up)…")
      195 +            self._set(State.STARTING_DB,
      196 +                      "wiping data volumes…" if wipe else "starting databases (make up)…"
          +)
      197
      198          # Record this task so a stop arriving mid-startup can cancel it.
      199          self._start_task = asyncio.current_task()
      200          # Run the heavy lifting outside the lock so the SSE stream keeps flowing,
      201          # but guard re-entry with a simple state check.
      202          try:
      202 -            await self._do_start()
      203 +            await self._do_start(wipe)
      204              return {"ok": True, "state": self._state.state.value, "message": self._state.
           message}
      205          except asyncio.CancelledError:
      206              # stop() cancelled startup; it will signal/clean any launched procs

⏺ Update(webapp/app/manager.py)
  ⎿  Added 11 lines, removed 1 line
      213          finally:
      214              self._start_task = None
      215
      216 -    async def _do_start(self) -> None:
      216 +    async def _do_start(self, wipe: bool = False) -> None:
      217 +        # 0. Optional fresh start: wipe both data volumes so the target is built
      218 +        #    from an empty database, entirely from the WAL stream.
      219 +        if wipe:
      220 +            self._set(State.STARTING_DB, "wiping data volumes (make clean)…")
      221 +            clean = await self._run_make("clean", 120)
      222 +            if clean.returncode != 0:
      223 +                raise RuntimeError(
      224 +                    f"make clean failed: {clean.stderr.strip() or clean.stdout.strip()}"
      225 +                )
      226 +
      227          # 1. Databases (blocks on healthchecks via `make up` -> `make wait`).
      228          self._set(State.STARTING_DB, "starting databases (make up)…")
      229          up = await self._run_make("up", 180)

⏺ Now the API endpoint:

⏺ Update(webapp/app/main.py)
  ⎿  Added 3 lines, removed 2 lines
      48
      49
      50  @app.post("/api/start")
      51 -async def api_start():
      51 +async def api_start(wipe: bool = False):
      52      if manager.snapshot["state"] not in {s.value for s in (State.IDLE, State.STOPPED, Stat
          e.ERROR)}:
      53          return JSONResponse(
      54              {"ok": False, "state": manager.snapshot["state"], "message": "already running"
          },
      55              status_code=409,
      56          )
      57      # Kick off the sequence in the background; progress is streamed over /events.
      58 -    asyncio.create_task(manager.start())
      58 +    # wipe=true runs `make clean` first so the target builds from an empty DB.
      59 +    asyncio.create_task(manager.start(wipe=wipe))
      60      await asyncio.sleep(0)  # let the first state transition land
      61      return JSONResponse(manager.snapshot, status_code=202)
      62

⏺ Now the UI — checkbox + JS:

⏺ Update(webapp/app/templates/index.html)
  ⎿  Added 3 lines
      18    <section class="controls">
      19      <button id="btn-start">▶ Start demo</button>
      20      <button id="btn-stop" disabled>■ Stop demo</button>
      21 +    <label class="wipe" title="Run `make clean` first so the target is built from an empty
         + database, entirely from the WAL stream.">
      22 +      <input type="checkbox" id="wipe" /> Start fresh (wipe data)
      23 +    </label>
      24      <span id="phase-msg" class="phase">idle</span>
      25    </section>
      26

⏺ Update(webapp/app/static/app.js)
  ⎿  Added 2 lines, removed 1 line
      88
      89  btnStart.addEventListener("click", async () => {
      90    btnStart.disabled = true;
      91 -  await post("/api/start");
      91 +  const wipe = $("wipe").checked;
      92 +  await post("/api/start?wipe=" + wipe);
      93  });
      94
      95  btnStop.addEventListener("click", async () => {

⏺ Disable the checkbox whenever Start is disabled, so it can't be toggled mid-run:

⏺ Update(webapp/app/static/app.js)
  ⎿  Added 1 line
      17    phaseMsg.textContent = snap.message || "";
      18
      19    btnStart.disabled = !START_STATES.has(state);
      20 +  $("wipe").disabled = btnStart.disabled;
      21    btnStop.disabled = state === "IDLE";
      22
      23    if (state !== "RUNNING") {

⏺ Add a little style for the checkbox label, then run the fresh-wipe demo to verify the new option
  end-to-end.

⏺ Update(webapp/app/static/style.css)
  ⎿  Added 10 lines
      73
      74  .phase { color: var(--muted); }
      75
      76 +.wipe {
      77 +  display: inline-flex;
      78 +  align-items: center;
      79 +  gap: 6px;
      80 +  color: var(--muted);
      81 +  cursor: pointer;
      82 +  user-select: none;
      83 +}
      84 +.wipe input:disabled { cursor: not-allowed; }
      85 +
      86  .tables {
      87    display: grid;
      88    grid-template-columns: 1fr 1fr;

⏺ Bash(cd /Users/kh/devspace/fab1/webapp && .venv/bin/python -c "import ast;
      ast.parse(open('app/manager.py').read()); ast.parse(open('app/main.py').read()); print('sy…)
  ⎿  Running in the background (↓ to manage)

  Read 1 file (ctrl+o to expand)

⏺ Background command "Syntax check, boot server, start with wipe" completed (exit code 0)

⏺ Wipe phase engaged (wiping data volumes (make clean)…). Poll to RUNNING, then confirm the target was
  built from empty (proving the wipe worked).

⏺ Bash(echo "=== poll to RUNNING ==="
⏺     for i in $(seq 1 60); do…)
  ⎿  Running…
     === poll to RUNNING ===
✻ Ima[1] RUNNING 11s · ↓ 4.6k tokens)
     === tables (should be small, freshly built from empty) ===
─────… +2 lines (ctrl+o to expand)─────────────────────────────────────────────────────────────────────────

⏺ Wipe confirmed — only 3 rows, ids starting near 1 (was 35 rows starting at id 19 before). The target was
  built from an empty DB entirely via WAL. Let it run a few seconds, then stop and clean up.

⏺ Bash(echo "=== growth (proves live build from empty) ==="
      for i in 1 2 3; do…)
  ⎿  === growth (proves live build from empty) ===
     source=8 target=8 in_sync=True
     source=8 target=8 in_sync=True
     … +5 lines (ctrl+o to expand)

⏺ Done. The wipe option works end-to-end.

  What was added:
  - manager.start(wipe=False) → _do_start(wipe) runs make clean (wipes both data volumes) before make up
  when wipe is set. It's tracked/cancellable like every other make, so the mid-startup-kill hardening
  covers it too.
  - POST /api/start?wipe=true|false passes it through.
  - UI: a "Start fresh (wipe data)" checkbox next to Start (tooltip explains it builds the target from an
  empty DB via WAL). The checkbox disables whenever Start is disabled.

  Verified fresh run:
  phase: wiping data volumes (make clean)… → STARTING_DB → … → RUNNING
  tables: 3 rows, ids starting near 1   (was 35 rows @ id 19 before the wipe)
  growth: 3 → 8 → 9, in_sync=True throughout
  stop:  ok: true, no warnings
  final: all clean

  This is the from-scratch demonstration you asked about earlier — target assembled entirely from the WAL
  stream off an empty database. Leaving the box unchecked keeps the persisted volumes (faster restart, data
  survives across runs); checking it gives the clean build-from-zero. Default is off.

✻ Crunched for 1m 44s

❯ let me read the user guide and run the web app. Anything I should keep in mind?

⏺ Few things to keep in mind:

  Guide gap — I added the "Start fresh (wipe data)" checkbox after writing USER_GUIDE.md, so §4 doesn't
  mention it. The guide is otherwise accurate. Want me to add it?

  Before you start:
  - Docker must be running.
  - Run uvicorn from webapp/ with the venv active:
  cd /Users/kh/devspace/fab1/webapp && source .venv/bin/activate
  uvicorn app.main:app --port 8000
  - Then open http://localhost:8000. (Web app on 8000; databases on 5433/5434.)

  Using it:
  - Start fresh checkbox — checked = wipes both data volumes first, target builds from empty (slower, true
  from-scratch demo). Unchecked = reuses persisted volumes (faster, data survives across runs). Right now
  both volumes are empty/clean, so first run either way starts near-empty.
  - Brief OUT OF SYNC ✗ flickers during change bursts are normal — settles back to IN SYNC ✓.
  - Startup walks STARTING_DB → STARTING_CONSUMER (waiting for slot) → RUNNING; the slot-wait is deliberate
  (producer must not write first).

  Shutting down:
  - Click Stop demo — it tears down and shows ✓ verified: no demo processes remain. If you instead just
  ctrl-c uvicorn, it also tears down (the shutdown hook runs Stop).
  - Don't kill -9 uvicorn — that skips the hook and can leave the consumer holding its slot. If that ever
  happens: make slots then make drop-slot.

  State right now: everything stopped, no containers, volumes empty. Clean slate.

✻ Brewed for 19s

❯ yes, integrate the start fresh option into USER_GUIDE.md

  Read 1 file (ctrl+o to expand)

❯ yes, integrate the start fresh option into USER_GUIDE.md

  Read 1 file (ctrl+o to expand)

⏺ Update(docs/USER_GUIDE.md)
  ⎿  Added 10 lines, removed 3 lines
      142
      143  ### Step 3 — drive the demo
      144
      145 -1. Click **▶ Start demo**. The status badge walks through
      145 +1. (Optional) Tick **Start fresh (wipe data)** before starting. This runs
      146 +   `make clean` first, wiping both data volumes so the target is built from an
      147 +   **empty** database, entirely from the WAL stream — the true from-scratch
      148 +   demonstration. Leave it **unchecked** to reuse whatever is already in the
      149 +   volumes (faster restart; data survives across runs). See "Fresh vs. reuse"
      150 +   below.
      151 +2. Click **▶ Start demo**. The status badge walks through
      152     `STARTING_DB → STARTING_CONSUMER → (waiting for slot) → STARTING_PRODUCER →
      147 -   RUNNING`. Under the hood it runs `make up`, launches the consumer, **waits for
      148 -   the replication slot to go active**, then launches the producer — so the golden
      153 +   RUNNING` (with a `wiping data volumes…` phase first if you ticked the box).
      154 +   Under the hood it runs `make up`, launches the consumer, **waits for the
      155 +   replication slot to go active**, then launches the producer — so the golden
      156     rule (§2) is enforced for you.
      157  2. Once **RUNNING**, the page shows **SOURCE (5433)** on the left and **TARGET
      158     (5434)** on the right, refreshing about once a second, with an **IN SYNC ✓ /

⏺ Now renumber the following list items (they were 2, 3):

⏺ Update(docs/USER_GUIDE.md)
  ⎿  Added 2 lines, removed 2 lines
      154     Under the hood it runs `make up`, launches the consumer, **waits for the
      155     replication slot to go active**, then launches the producer — so the golden
      156     rule (§2) is enforced for you.
      157 -2. Once **RUNNING**, the page shows **SOURCE (5433)** on the left and **TARGET
      157 +3. Once **RUNNING**, the page shows **SOURCE (5433)** on the left and **TARGET
      158     (5434)** on the right, refreshing about once a second, with an **IN SYNC ✓ /
      159     OUT OF SYNC ✗** badge. Rows that exist on only one side are highlighted —
      160     that's replication lag you can watch close in real time.
      161 -3. Click **■ Stop demo** when done. It stops the producer, stops the consumer
      161 +4. Click **■ Stop demo** when done. It stops the producer, stops the consumer
      162     gracefully (so the slot is dropped), tears down the containers, and then
      163     **verifies** nothing is left running. The log strip shows the result:
      164

⏺ Now add the "Fresh vs. reuse" explainer after the step list, before "Which path should I use?":

⏺ Update(docs/USER_GUIDE.md)
  ⎿  Added 13 lines
      173  Quitting the server (ctrl-c on uvicorn) also tears the demo down — it won't leave
      174  the demo running.
      175
      176 +### Fresh vs. reuse (the "Start fresh" checkbox)
      177 +
      178 +| | **Start fresh** ticked | Left unchecked |
      179 +|---|---|---|
      180 +| What it does | `make clean` first — wipes both data volumes | reuses the existing volum
          +es |
      181 +| Tables start | empty; the target is rebuilt entirely from WAL | wherever the last run l
          +eft them |
      182 +| Speed | slower (volumes recreated, ids restart near 1) | faster |
      183 +| Use when | you want the honest from-zero demonstration | you just want to watch it stre
          +am again |
      184 +
      185 +Note: `make down` (and **Stop demo**) keep the data volumes; only **Start fresh**
      186 +or `make clean` wipe them. So if a previous run left the source and target already
      187 +in sync, an un-ticked start will simply *continue* from there.
      188 +
      189  ### Which path should I use?
      190
      191  - **Command line** when you want to *see the mechanism* — the consumer printing

⏺ Done. USER_GUIDE.md §4 now covers the Start fresh (wipe data) checkbox:

  - New step 1 — tick it to make clean first (target built from empty, true from-scratch); unchecked reuses
  volumes.
  - Updated startup walk-through notes the wiping data volumes… phase, steps renumbered.
  - New "Fresh vs. reuse" table comparing both modes, with the note that make down/Stop keep volumes — only
  Start fresh / make clean wipe them (explains why an un-ticked restart can begin already in sync).

  Guide now matches the actual UI.

✻ Sautéed for 37s

───────────────────────────────────────────────────────────────────────────────────────────────────────────
❯ commit this
───────────────────────────────────────────────────────────────────────────────────────────────────────────
  ? for shortcuts · ← for agents
```
...
※ recap: Goal: a PostgreSQL WAL CDC demo with a Go app and a web console. Latest work restructured the root README into a repo overview
  linking both component READMEs, committed and pushed as fbad04c. Next action is yours: nothing pending. (disable recaps in /config)

❯ a fine day's work.

⏺ Solid run. From custom WAL messages → full table CDC across two Postgres, web console on top, licensed, documented, and shipped public.
  🪨

  Rest up.

✻ Baked for 3s

  Press Ctrl-C again to exit
...

Resume this session with:
claude --resume 7c0ccc1e-e68d-45bd-b3b5-fa3c1f4ecd91
kh@MacBookPro fab1 %