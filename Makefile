# Load .env if present so make targets see PG_SOURCE_DSN etc.
ifneq (,$(wildcard .env))
include .env
export
endif

SLOT ?= wal_demo_slot
PSQL_SRC = docker exec -i wal_demo_src psql -U postgres -d waldemo
PSQL_DST = docker exec -i wal_demo_dst psql -U postgres -d waldemo

.PHONY: help env up down wait logs build vet consumer producer \
        psql-src psql-dst slots drop-slot show diff clean web clean-slate

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

env: ## Create .env from example if missing
	@test -f .env || (cp .env.example .env && echo "created .env from .env.example")

up: env ## Start source + target postgres and wait until both healthy
	docker compose up -d
	@$(MAKE) wait

wait: ## Block until both postgres healthchecks pass
	@echo "waiting for postgres (source + target)..."
	@until [ "$$(docker inspect -f '{{.State.Health.Status}}' wal_demo_src 2>/dev/null)" = "healthy" ] \
	    && [ "$$(docker inspect -f '{{.State.Health.Status}}' wal_demo_dst 2>/dev/null)" = "healthy" ]; do sleep 1; done
	@echo "postgres healthy (source + target)"

down: ## Stop both, keep volumes
	docker compose down

clean: ## Stop both and delete data volumes
	docker compose down -v

logs: ## Tail postgres logs
	docker compose logs -f

build: ## Build both binaries
	go build ./...

vet: ## go vet
	go vet ./...

consumer: env ## Run the consumer (streams source WAL -> applies to target; ctrl-c for graceful shutdown)
	go run ./cmd/consumer

producer: env ## Run the producer (continuous insert/update/delete on source; ctrl-c to stop)
	go run ./cmd/producer

psql-src: ## psql shell on the source
	$(PSQL_SRC)

psql-dst: ## psql shell on the target
	$(PSQL_DST)

slots: ## List logical replication slots (on source)
	$(PSQL_SRC) -c "SELECT slot_name, plugin, active, restart_lsn, confirmed_flush_lsn FROM pg_replication_slots;"

drop-slot: ## Force-drop the slot (use if a consumer died without cleanup)
	$(PSQL_SRC) -c "SELECT pg_drop_replication_slot('$(SLOT)');"

show: ## Print both orders tables side by side
	@echo "=== SOURCE (5433) ==="; $(PSQL_SRC) -c "SELECT * FROM orders ORDER BY id;" 2>/dev/null || echo "no orders table yet"
	@echo "=== TARGET (5434) ==="; $(PSQL_DST) -c "SELECT * FROM orders ORDER BY id;" 2>/dev/null || echo "no orders table yet"

diff: ## Show rows that differ between source and target (empty = in sync)
	@$(PSQL_SRC) -At -c "SELECT id,total_cents,status FROM orders ORDER BY id" > /tmp/wal_src.txt 2>/dev/null; \
	 $(PSQL_DST) -At -c "SELECT id,total_cents,status FROM orders ORDER BY id" > /tmp/wal_dst.txt 2>/dev/null; \
	 if diff -u /tmp/wal_src.txt /tmp/wal_dst.txt; then echo "IN SYNC ✓"; else echo "OUT OF SYNC ✗"; fi

web: ## Run the web console (http://127.0.0.1:8000); clean-slate runs on exit
	@trap '$(MAKE) -C $(CURDIR) clean-slate' EXIT; \
	 cd webapp && { [ -d .venv ] && . .venv/bin/activate || true; } && \
	 python -m app

clean-slate: ## Force-kill any lingering demo processes (producer/consumer/web) + stop containers
	@echo "clean-slate: killing lingering demo processes…"
	@# go producer/consumer: make -> go run -> compiled binary (whole tree); graceful then hard
	@pkill -INT  -f 'cmd/(consumer|producer)'        2>/dev/null || true
	@sleep 1
	@pkill -KILL -f 'cmd/(consumer|producer)'        2>/dev/null || true
	@pkill -KILL -f 'go-build/.*(consumer|producer)' 2>/dev/null || true
	@pkill -KILL -f 'make (consumer|producer)'       2>/dev/null || true
	@# web console (uvicorn / python -m app): SIGTERM is sometimes ignored, so escalate to SIGKILL
	@pkill -TERM -f 'app\.main:app'                  2>/dev/null || true
	@pkill -TERM -f 'python -m app'                  2>/dev/null || true
	@sleep 1
	@pkill -KILL -f 'app\.main:app'                  2>/dev/null || true
	@pkill -KILL -f 'python -m app'                  2>/dev/null || true
	@# containers (keep data volumes; use `make clean` to also wipe them)
	@docker compose down 2>/dev/null || true
	@echo "clean-slate: verifying…"
	@strays=$$(pgrep -fl 'cmd/(consumer|producer)|go-build/.*(consumer|producer)|app\.main:app|python -m app' 2>/dev/null | grep -v 'clean-slate' || true); \
	 if [ -n "$$strays" ]; then echo "  ✗ still running:"; echo "$$strays" | sed 's/^/    /'; else echo "  ✓ no lingering demo processes"; fi
	@if [ -n "$$(docker compose ps -q 2>/dev/null)" ]; then echo "  ✗ demo containers still up"; else echo "  ✓ no demo containers"; fi
