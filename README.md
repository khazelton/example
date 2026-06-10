# postgres-wal-demo

[![License: Apache 2.0](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

A teaching demo of **change-data capture (CDC) over PostgreSQL logical WAL**: a
real `orders` table on a **source** database is replicated, row for row, onto a
duplicate table in a **separate target** database — by streaming the source's
write-ahead log off a logical replication slot, decoding the `pgoutput`
INSERT/UPDATE/DELETE messages, and replaying them as SQL. The target copy is
built entirely from the log; nothing writes to it directly.

It is the same machinery behind Debezium and Postgres' own native logical
replication, with the apply side hand-rolled so every step is visible.

The repo has two parts:

## 1. Go WAL CDC app — [`docs/GO_APP.md`](docs/GO_APP.md)

The core engine: a **producer** that drives random INSERT/UPDATE/DELETE on the
source, and a **consumer** that holds a replication slot, decodes the WAL, and
applies each change to the target. Plus a `docker-compose.yml` with the two
Postgres instances and a `Makefile` to run it all (`make up` → `make consumer` →
`make producer` → `make diff`).

→ **[Go app README](docs/GO_APP.md)** · deep dive: [`docs/NARRATIVE.md`](docs/NARRATIVE.md)

## 2. Web console demo — [`webapp/README.md`](webapp/README.md)

A browser console that drives the Go demo: one button starts the whole pipeline,
one stops it cleanly; a live **IN SYNC / OUT OF SYNC** badge tracks the two
tables, side-by-side query panels snapshot each, and a logs window streams the
raw producer/consumer output. It only shells out to the existing `make` targets —
it changes nothing in the Go demo.

→ **[Web app README](webapp/README.md)** · deep dive: [`docs/WEBAPP_NARRATIVE.md`](docs/WEBAPP_NARRATIVE.md)

## Where to start

- **Just want to see it run in a browser?** → [`webapp/README.md`](webapp/README.md)
- **Want to understand the CDC mechanics / run it from the CLI?** → [`docs/GO_APP.md`](docs/GO_APP.md)

## License

[Apache License 2.0](LICENSE).
